package udb_postgresql

import (
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/helper/resource"
	"github.com/ucloud/ucloud-sdk-go/ucloud"
)

// describeInstanceByID returns one instance by InstanceID, or a not-found
// error. GetUPgSQLInstance answers with a single DataSet object. Once the
// backing resource is released the gateway fails the detail lookup with
// "150 Service unavailable"; that answer is verified against the zone list
// and treated as not found only when the instance is really gone.
func describeInstanceByID(client *ucloud.Client, instanceId, zone string) (map[string]interface{}, error) {
	if instanceId == "" {
		return nil, newNotFoundError(getNotFoundMessage("udb_postgresql_instance", instanceId))
	}

	payload := basePayload(client, zone)
	payload["InstanceID"] = instanceId

	resp, err := invoke(client, "GetUPgSQLInstance", payload)
	if err != nil {
		if isResourceGoneError(err) {
			return nil, confirmInstanceGone(client, instanceId, zone, err)
		}
		return nil, err
	}

	item := payloadMap(resp, "DataSet")
	if item == nil || payloadString(item, "InstanceID") == "" {
		return nil, newNotFoundError(getNotFoundMessage("udb_postgresql_instance", instanceId))
	}
	if state := payloadString(item, "State"); state == postgresqlStateDeleted {
		return nil, newNotFoundError(getNotFoundMessage("udb_postgresql_instance", instanceId))
	}
	return item, nil
}

// isResourceGoneError reports whether the gateway rejected the detail lookup
// because the backing resource no longer exists. The public gateway surfaces
// this as RetCode 150 "Service unavailable" after the resource system released
// the instance.
func isResourceGoneError(err error) bool {
	if err == nil {
		return false
	}
	message := err.Error()
	return strings.Contains(message, "150") && strings.Contains(message, "Service unavailable")
}

// confirmInstanceGone double-checks a resource-gone detail error against the
// instance list so a transient outage is never mistaken for a deletion.
func confirmInstanceGone(client *ucloud.Client, instanceId, zone string, cause error) error {
	instances, err := listInstances(client, zone)
	if err != nil {
		return cause
	}
	for _, item := range instances {
		if payloadString(item, "InstanceID") == instanceId {
			return cause
		}
	}
	return newNotFoundError(getNotFoundMessage("udb_postgresql_instance", instanceId))
}

// listInstances returns every instance visible in the given zone (or region
// when zone is empty). ListUPgSQLInstance answers with a DataSet array and is
// not paginated.
func listInstances(client *ucloud.Client, zone string) ([]map[string]interface{}, error) {
	resp, err := invoke(client, "ListUPgSQLInstance", basePayload(client, zone))
	if err != nil {
		return nil, err
	}

	var result []map[string]interface{}
	dataSet, _ := resp["DataSet"].([]interface{})
	for _, item := range dataSet {
		if m, ok := item.(map[string]interface{}); ok {
			result = append(result, m)
		}
	}
	return result, nil
}

// getDefaultParamGroupID resolves the default parameter template for a DB
// version via ListUPgSQLParamTemplate. Default templates are the ones the
// control plane marks as not modifiable; the response field is Data.
func getDefaultParamGroupID(client *ucloud.Client, zone, dbVersion string) (int, error) {
	resp, err := invoke(client, "ListUPgSQLParamTemplate", basePayload(client, zone))
	if err != nil {
		return 0, err
	}
	dataSet, _ := resp["Data"].([]interface{})
	for _, item := range dataSet {
		m, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		if normalizeDBVersion(payloadString(m, "DBVersion")) != dbVersion {
			continue
		}
		if modifiable, ok := m["Modifiable"].(bool); ok && modifiable {
			continue
		}
		return payloadInt(m, "GroupID"), nil
	}
	return 0, fmt.Errorf("no default param template found for version %s", dbVersion)
}

// instanceStateRefreshFunc drives a StateChangeConf: it reports the current
// instance state, mapping any non-target state to pending and aborting on
// terminal failure states.
func instanceStateRefreshFunc(client *ucloud.Client, instanceId, zone string, target []string) resource.StateRefreshFunc {
	return func() (interface{}, string, error) {
		instance, err := describeInstanceByID(client, instanceId, zone)
		if err != nil {
			if isNotFoundError(err) {
				if isStringIn(postgresqlStateDeleted, target) {
					return nil, postgresqlStateDeleted, nil
				}
				return nil, statusPending, nil
			}
			return nil, "", err
		}

		state := payloadString(instance, "State")
		if !isStringIn(state, target) {
			if isStringIn(state, failedStates) {
				return nil, "", fmt.Errorf("postgresql instance %q is in state %q", instanceId, state)
			}
			state = statusPending
		}
		return instance, state, nil
	}
}

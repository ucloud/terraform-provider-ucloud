package udb_postgresql_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/terraform"
	"github.com/terraform-providers/terraform-provider-ucloud/internal/acceptancetest"
	productpostgresql "github.com/terraform-providers/terraform-provider-ucloud/products/udb_postgresql"
	"github.com/ucloud/ucloud-sdk-go/ucloud"
	"github.com/ucloud/ucloud-sdk-go/ucloud/auth"
)

var testAccHarness = acceptancetest.New()

var testAccProviders = testAccHarness.Providers

func testAccPreCheck(t *testing.T) {
	testAccHarness.PreCheck(t)
}

func newAccPostgreSQLClient(
	config *ucloud.Config,
	credential *auth.Credential,
	handlers []ucloud.HttpRequestHandler,
) interface{} {
	cfg := *config
	cfg.Timeout = 60 * time.Second
	client := ucloud.NewClient(&cfg, credential)
	for _, handler := range handlers {
		_ = client.AddHttpRequestHandler(handler)
	}
	return client
}

func testAccPostgreSQLClient() (*ucloud.Client, error) {
	client, err := testAccHarness.ProductClient(productpostgresql.Name, newAccPostgreSQLClient)
	if err != nil {
		return nil, err
	}
	typed, ok := client.(*ucloud.Client)
	if !ok {
		return nil, fmt.Errorf("unexpected acceptance client type %T", client)
	}
	return typed, nil
}

func accInvoke(client *ucloud.Client, action string, payload map[string]interface{}) (map[string]interface{}, error) {
	payload["Action"] = action
	req := client.NewGenericRequest()
	if err := req.SetPayload(payload); err != nil {
		return nil, err
	}
	resp, err := client.GenericInvoke(req)
	if err != nil {
		return nil, err
	}
	if resp.GetRetCode() != 0 {
		return nil, fmt.Errorf("api %s ret code %d: %s", action, resp.GetRetCode(), resp.GetMessage())
	}
	return resp.GetPayload(), nil
}

func accDescribePostgreSQLInstance(client *ucloud.Client, instanceId, zone string) (map[string]interface{}, error) {
	cfg := client.GetConfig()
	payload := map[string]interface{}{
		"Region":     cfg.Region,
		"ProjectId":  cfg.ProjectId,
		"Zone":       zone,
		"InstanceID": instanceId,
	}
	resp, err := accInvoke(client, "GetUPgSQLInstance", payload)
	if err != nil {
		return nil, err
	}
	item, ok := resp["DataSet"].(map[string]interface{})
	if !ok || item["InstanceID"] == "" || item["InstanceID"] == nil {
		return nil, fmt.Errorf("postgresql instance %q not found", instanceId)
	}
	if state, _ := item["State"].(string); state == "Deleted" {
		return nil, fmt.Errorf("postgresql instance %q is deleted", instanceId)
	}
	return item, nil
}

func testAccCheckPostgreSQLInstanceExists(name string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		item, ok := state.RootModule().Resources[name]
		if !ok {
			return fmt.Errorf("not found: %s", name)
		}
		client, err := testAccPostgreSQLClient()
		if err != nil {
			return err
		}
		_, err = accDescribePostgreSQLInstance(client, item.Primary.ID, item.Primary.Attributes["availability_zone"])
		return err
	}
}

func testAccCheckPostgreSQLInstanceDestroy(state *terraform.State) error {
	for _, item := range state.RootModule().Resources {
		if item.Type != "ucloud_udb_postgresql_instance" {
			continue
		}
		client, err := testAccPostgreSQLClient()
		if err != nil {
			return err
		}
		if _, err := accDescribePostgreSQLInstance(client, item.Primary.ID, item.Primary.Attributes["availability_zone"]); err == nil {
			return fmt.Errorf("postgresql instance %q still exists", item.Primary.ID)
		}
	}
	return nil
}

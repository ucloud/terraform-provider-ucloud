package udb_postgresql

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"os/user"
	"path/filepath"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/helper/hashcode"
	"github.com/hashicorp/terraform-plugin-sdk/helper/schema"
)

const (
	defaultTag = "Default"

	defaultPasswordNum = "012346789"
	defaultPasswordStr = "abcdefghijklmnopqrstuvwxyz"
	defaultPasswordSpe = "-_"

	// lifecycle states reported by GetUPgSQLInstance / ListUPgSQLInstance.
	// The control plane reports both the legacy UDB spellings (Init, Fail,
	// Shutoff, ...) and the UPgSQL spellings (Initing, InitFailed, Stopped,
	// ...); both are accepted and matched by state helpers below.
	postgresqlStateRunning        = "Running"
	postgresqlStateStarting       = "Starting"
	postgresqlStateUpgrading      = "Upgrading"
	postgresqlStatePromoting      = "Promoting"
	postgresqlStateRecovering     = "Recovering"
	postgresqlStateStopping       = "Stopping"
	postgresqlStateDeleting       = "Deleting"
	postgresqlStateStopped        = "Stopped"
	postgresqlStateShutoff        = "Shutoff"
	postgresqlStateDeleted        = "Deleted"
	postgresqlStateInit           = "Init"
	postgresqlStateIniting        = "Initing"
	postgresqlStateFail           = "Fail"
	postgresqlStateInitFailed     = "InitFailed"
	postgresqlStateStartFail      = "StartFail"
	postgresqlStateStartFailed    = "StartFailed"
	postgresqlStateRecoverFail    = "RecoverFail"
	postgresqlStateRecoverFail2   = "RecoverFailed"
	postgresqlStateShutdownFail   = "ShutdownFail"
	postgresqlStateShutdownFailed = "ShutdownFailed"
	postgresqlStateDeleteFail     = "DeleteFail"
	postgresqlStateDeleteFailed   = "DeleteFailed"
	postgresqlStateUpgradeFail    = "UpgradeFail"

	statusPending = "pending"
)

// dbVersionList is the supported DBVersion values for the PostgreSQL product,
// as reported by ListUPgSQLVersion.
var dbVersionList = []string{
	"postgresql-9.6",
	"postgresql-10.4",
	"postgresql-12.8",
	"postgresql-13.4",
	"postgresql-14.10",
	"postgresql-15.7",
	"postgresql-16.2",
	"postgresql-17.5",
	"postgresql-18.3",
}

// dbMachineTypeList is the supported machine types (o.pgsql*), as reported by
// ListUPgSQLMachineType. The specification class is fixed to O by this product.
var dbMachineTypeList = []string{
	"o.pgsql2m.medium",   // 2C4G
	"o.pgsql2m.xlarge",   // 4C8G
	"o.pgsql2m.2xlarge",  // 8C16G
	"o.pgsql2m.4xlarge",  // 16C32G
	"o.pgsql2m.8xlarge",  // 32C64G
	"o.pgsql4m.xlarge",   // 4C16G
	"o.pgsql4m.2xlarge",  // 8C32G
	"o.pgsql4m.4xlarge",  // 16C64G
	"o.pgsql4m.8xlarge",  // 32C128G
	"o.pgsql4m.16xlarge", // 64C256G
}

// stoppedStates lists every backend spelling of a stopped instance.
var stoppedStates = []string{postgresqlStateStopped, postgresqlStateShutoff}

// failedStates lists terminal failure states that must abort state waits.
var failedStates = []string{
	postgresqlStateFail,
	postgresqlStateInitFailed,
	postgresqlStateStartFail,
	postgresqlStateStartFailed,
	postgresqlStateRecoverFail,
	postgresqlStateRecoverFail2,
	postgresqlStateShutdownFail,
	postgresqlStateShutdownFailed,
	postgresqlStateDeleteFail,
	postgresqlStateDeleteFailed,
	postgresqlStateUpgradeFail,
}

type providerError struct {
	errorCode string
	message   string
}

func (err *providerError) Error() string {
	return fmt.Sprintf("[ERROR] Terraform UCloud Provider Error: Code: %s Message: %s", err.errorCode, err.message)
}

func newNotFoundError(message string) error {
	return &providerError{errorCode: "Notfound", message: message}
}

func getNotFoundMessage(product, id string) string {
	return fmt.Sprintf("the specified %s %s is not found", product, id)
}

func isNotFoundError(err error) bool {
	providerErr, ok := err.(*providerError)
	return ok && (providerErr.errorCode == "Notfound" || strings.Contains(strings.ToLower(providerErr.message), "notfound"))
}

func isStringIn(value string, choices []string) bool {
	for _, choice := range choices {
		if value == choice {
			return true
		}
	}
	return false
}

func payloadString(m map[string]interface{}, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

// payloadInt decodes a JSON number (float64) or integer into an int. The SDK
// generic response unmarshals every number into float64.
func payloadInt(m map[string]interface{}, key string) int {
	switch v := m[key].(type) {
	case float64:
		return int(v)
	case int:
		return v
	case int64:
		return int(v)
	}
	return 0
}

// payloadMap returns one nested object field, or nil when absent.
func payloadMap(m map[string]interface{}, key string) map[string]interface{} {
	if v, ok := m[key].(map[string]interface{}); ok {
		return v
	}
	return nil
}

func timestampToString(timestamp int) string {
	if timestamp <= 0 {
		return ""
	}
	return time.Unix(int64(timestamp), 0).Format(time.RFC3339)
}

// normalizeInstanceMode maps the backend instance mode values onto the stable
// schema values Normal / HA.
func normalizeInstanceMode(mode string) string {
	switch strings.ToLower(mode) {
	case "ha":
		return "HA"
	case "normal", "sp", "standalone", "cn", "":
		return "Normal"
	default:
		return mode
	}
}

// normalizeDBVersion maps the display name reported by instance APIs (for
// example "PostgreSQL 9.6") back onto the canonical DBVersion identifier
// ("postgresql-9.6"). Canonical identifiers pass through unchanged.
func normalizeDBVersion(version string) string {
	if version == "" {
		return ""
	}
	lower := strings.ToLower(version)
	if strings.HasPrefix(lower, "postgresql-") {
		return lower
	}
	if strings.HasPrefix(lower, "postgresql ") {
		return "postgresql-" + strings.TrimSpace(version[len("postgresql "):])
	}
	return version
}

// instanceMachineType resolves the machine type ID from one instance payload.
// Instance APIs report MachineType as a description ("2C4G") and carry the
// canonical ID in MachineConfig.ID.
func instanceMachineType(instance map[string]interface{}) string {
	if config := payloadMap(instance, "MachineConfig"); config != nil {
		if id := payloadString(config, "ID"); id != "" {
			return id
		}
	}
	machineType := payloadString(instance, "MachineType")
	if isStringIn(machineType, dbMachineTypeList) {
		return machineType
	}
	return ""
}

func schemaSetToStringSlice(value interface{}) []string {
	set, ok := value.(*schema.Set)
	if !ok {
		return nil
	}
	result := make([]string, 0, set.Len())
	for _, item := range set.List() {
		result = append(result, item.(string))
	}
	return result
}

func hashStringArray(values []string) string {
	var buffer bytes.Buffer
	for _, value := range values {
		buffer.WriteString(fmt.Sprintf("%s-", value))
	}
	return fmt.Sprintf("%d", hashcode.String(buffer.String()))
}

func writeToFile(filePath string, data interface{}) error {
	absPath, err := getAbsPath(filePath)
	if err != nil {
		return err
	}

	var content []byte
	switch value := data.(type) {
	case string:
		content = []byte(value)
	default:
		content, err = json.MarshalIndent(value, "", "\t")
		if err != nil {
			return fmt.Errorf("MarshalIndent data %#v and got an error: %#v", data, err)
		}
	}
	_ = os.Remove(absPath)
	return ioutil.WriteFile(absPath, content, 0644)
}

func getAbsPath(filePath string) (string, error) {
	if strings.HasPrefix(filePath, "~") {
		currentUser, err := user.Current()
		if err != nil {
			return "", fmt.Errorf("get current user got an error: %#v", err)
		}
		if currentUser.HomeDir != "" {
			filePath = strings.Replace(filePath, "~", currentUser.HomeDir, 1)
		}
	}
	return filepath.Abs(filePath)
}

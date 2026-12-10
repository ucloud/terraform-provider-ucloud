package udb_postgresql

import (
	"fmt"
	"strconv"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/helper/validation"
)

func resourceUCloudPostgreSQLInstance() *schema.Resource {
	return &schema.Resource{
		Create: resourceUCloudPostgreSQLInstanceCreate,
		Read:   resourceUCloudPostgreSQLInstanceRead,
		Update: resourceUCloudPostgreSQLInstanceUpdate,
		Delete: resourceUCloudPostgreSQLInstanceDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},

		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(30 * time.Minute),
			Update: schema.DefaultTimeout(30 * time.Minute),
			Delete: schema.DefaultTimeout(10 * time.Minute),
		},

		Schema: map[string]*schema.Schema{
			"availability_zone": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},

			"name": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringLenBetween(6, 63),
			},

			"db_version": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Default:      "postgresql-13.4",
				ValidateFunc: validation.StringInSlice(dbVersionList, false),
			},

			"machine_type": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringInSlice(dbMachineTypeList, false),
			},

			"password": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				Sensitive:    true,
				ValidateFunc: validation.StringLenBetween(8, 30),
			},

			"instance_mode": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Default:      "HA",
				ValidateFunc: validation.StringInSlice([]string{"Normal", "HA"}, false),
			},

			"backup_zone": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},

			"disk_space": {
				Type:         schema.TypeInt,
				Required:     true,
				ValidateFunc: validation.IntBetween(20, 32000),
			},

			"port": {
				Type:         schema.TypeInt,
				Optional:     true,
				ForceNew:     true,
				Default:      5432,
				ValidateFunc: validation.IntBetween(1024, 65535),
			},

			"charge_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Default:      "Month",
				ValidateFunc: validation.StringInSlice([]string{"Month", "Year", "Dynamic"}, false),
			},

			"duration": {
				Type:         schema.TypeInt,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validation.IntBetween(1, 36),
			},

			"param_group_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},

			"vpc_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},

			"subnet_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},

			"tag": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},

			"remark": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringLenBetween(0, 255),
			},

			"private_ip": {
				Type:     schema.TypeString,
				Computed: true,
			},

			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},

			"cpu": {
				Type:     schema.TypeInt,
				Computed: true,
			},

			"memory": {
				Type:     schema.TypeInt,
				Computed: true,
			},

			"admin_user": {
				Type:     schema.TypeString,
				Computed: true,
			},

			"create_time": {
				Type:     schema.TypeString,
				Computed: true,
			},

			"expire_time": {
				Type:     schema.TypeString,
				Computed: true,
			},

			"modify_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}

func resourceUCloudPostgreSQLInstanceCreate(d *schema.ResourceData, meta interface{}) error {
	client, err := clientFromMeta(meta)
	if err != nil {
		return fmt.Errorf("error on getting client when creating postgresql instance, %s", err)
	}
	zone := d.Get("availability_zone").(string)

	password := d.Get("password").(string)
	if password == "" {
		password = fmt.Sprintf("%s%s%s",
			acctest.RandStringFromCharSet(5, defaultPasswordStr),
			acctest.RandStringFromCharSet(1, defaultPasswordSpe),
			acctest.RandStringFromCharSet(5, defaultPasswordNum))
	}

	name := d.Get("name").(string)
	if name == "" {
		name = resource.PrefixedUniqueId("tf-postgresql-instance-")
	}

	// resolve parameter group: user supplied or the default template
	var paramGroupID int
	if v, ok := d.GetOk("param_group_id"); ok {
		paramGroupID, err = strconv.Atoi(v.(string))
		if err != nil {
			return fmt.Errorf("error on setting param_group_id %q when creating postgresql instance, %s", v.(string), err)
		}
	} else {
		paramGroupID, err = getDefaultParamGroupID(client, zone, d.Get("db_version").(string))
		if err != nil {
			return err
		}
	}

	payload := basePayload(client, zone)
	payload["Name"] = name
	payload["AdminPassword"] = password
	payload["DBVersion"] = d.Get("db_version").(string)
	payload["DiskSpace"] = d.Get("disk_space").(int)
	payload["ParamGroupID"] = paramGroupID
	payload["MachineType"] = d.Get("machine_type").(string)
	payload["InstanceMode"] = d.Get("instance_mode").(string)
	payload["ChargeType"] = d.Get("charge_type").(string)
	duration := 1
	if v, ok := d.GetOk("duration"); ok {
		duration = v.(int)
	}
	payload["Quantity"] = duration
	payload["Port"] = d.Get("port").(int)

	if v, ok := d.GetOk("backup_zone"); ok {
		payload["BackupZone"] = v.(string)
	}
	if v, ok := d.GetOk("vpc_id"); ok {
		payload["VPCID"] = v.(string)
	}
	if v, ok := d.GetOk("subnet_id"); ok {
		payload["SubnetID"] = v.(string)
	}
	if v, ok := d.GetOk("tag"); ok {
		payload["Tag"] = v.(string)
	}

	resp, err := invoke(client, "CreateUPgSQLInstance", payload)
	if err != nil {
		return fmt.Errorf("error on creating postgresql instance, %s", err)
	}

	instanceId := payloadString(resp, "InstanceID")
	if instanceId == "" {
		return fmt.Errorf("empty InstanceID in create response")
	}
	d.SetId(instanceId)
	if _, ok := d.GetOk("password"); !ok {
		d.Set("password", password)
	}
	if _, ok := d.GetOk("name"); !ok {
		d.Set("name", name)
	}

	// wait until the instance is running
	stateConf := resource.StateChangeConf{
		Pending:    []string{statusPending},
		Target:     []string{postgresqlStateRunning},
		Timeout:    d.Timeout(schema.TimeoutCreate),
		Delay:      3 * time.Second,
		MinTimeout: 2 * time.Second,
		Refresh:    instanceStateRefreshFunc(client, instanceId, zone, []string{postgresqlStateRunning}),
	}
	if _, err := stateConf.WaitForState(); err != nil {
		return fmt.Errorf("error on waiting for postgresql instance %q complete creating, %s", instanceId, err)
	}

	// CreateUPgSQLInstance does not accept Remark; apply it after creation.
	// UpdateUPgSQLAttribute rejects an empty Name, so always send both fields.
	if v, ok := d.GetOk("remark"); ok {
		payload := basePayload(client, zone)
		payload["InstanceID"] = instanceId
		payload["Name"] = name
		payload["Remark"] = v.(string)
		if _, err := invoke(client, "UpdateUPgSQLAttribute", payload); err != nil {
			return fmt.Errorf("error on setting remark of postgresql instance %q, %s", instanceId, err)
		}
	}

	return resourceUCloudPostgreSQLInstanceRead(d, meta)
}

func resourceUCloudPostgreSQLInstanceRead(d *schema.ResourceData, meta interface{}) error {
	client, err := clientFromMeta(meta)
	if err != nil {
		return fmt.Errorf("error on getting client when reading postgresql instance, %s", err)
	}
	zone := d.Get("availability_zone").(string)

	instance, err := describeInstanceByID(client, d.Id(), zone)
	if err != nil {
		if isNotFoundError(err) {
			d.SetId("")
			return nil
		}
		return fmt.Errorf("error on reading postgresql instance %q, %s", d.Id(), err)
	}

	// support import by plain instance id: the detail response carries Zone
	if zone == "" {
		d.Set("availability_zone", payloadString(instance, "Zone"))
	}
	d.Set("name", payloadString(instance, "Name"))
	d.Set("db_version", normalizeDBVersion(payloadString(instance, "DBVersion")))
	d.Set("instance_mode", normalizeInstanceMode(payloadString(instance, "InstanceMode")))
	d.Set("backup_zone", payloadString(instance, "BackupZone"))
	d.Set("port", payloadInt(instance, "Port"))
	d.Set("private_ip", payloadString(instance, "IP"))
	d.Set("status", payloadString(instance, "State"))
	d.Set("cpu", payloadInt(instance, "Cpu"))
	d.Set("memory", payloadInt(instance, "MemoryLimit"))
	d.Set("disk_space", payloadInt(instance, "DiskSpace"))
	d.Set("charge_type", payloadString(instance, "ChargeType"))
	d.Set("vpc_id", payloadString(instance, "VPCID"))
	d.Set("subnet_id", payloadString(instance, "SubnetID"))
	d.Set("tag", payloadString(instance, "Tag"))
	d.Set("remark", payloadString(instance, "Remark"))
	d.Set("admin_user", payloadString(instance, "AdminUser"))
	d.Set("param_group_id", strconv.Itoa(payloadInt(instance, "ParamGroupID")))
	d.Set("create_time", timestampToString(payloadInt(instance, "CreateTime")))
	d.Set("expire_time", timestampToString(payloadInt(instance, "ExpiredTime")))
	d.Set("modify_time", timestampToString(payloadInt(instance, "ModifyTime")))
	if machineType := instanceMachineType(instance); machineType != "" {
		d.Set("machine_type", machineType)
	}

	return nil
}

func resourceUCloudPostgreSQLInstanceUpdate(d *schema.ResourceData, meta interface{}) error {
	client, err := clientFromMeta(meta)
	if err != nil {
		return fmt.Errorf("error on getting client when updating postgresql instance, %s", err)
	}
	zone := d.Get("availability_zone").(string)

	if d.HasChange("machine_type") || d.HasChange("disk_space") {
		payload := basePayload(client, zone)
		payload["InstanceID"] = d.Id()
		payload["InstanceMode"] = d.Get("instance_mode").(string)
		payload["MachineType"] = d.Get("machine_type").(string)
		payload["DiskSpace"] = d.Get("disk_space").(int)

		if _, err := invoke(client, "UpgradeUPgSQLInstance", payload); err != nil {
			return fmt.Errorf("error on resizing postgresql instance %q, %s", d.Id(), err)
		}

		stateConf := resource.StateChangeConf{
			Pending:    []string{statusPending},
			Target:     []string{postgresqlStateRunning},
			Timeout:    d.Timeout(schema.TimeoutUpdate),
			Delay:      3 * time.Second,
			MinTimeout: 2 * time.Second,
			Refresh:    instanceStateRefreshFunc(client, d.Id(), zone, []string{postgresqlStateRunning}),
		}
		if _, err := stateConf.WaitForState(); err != nil {
			return fmt.Errorf("error on waiting for resizing postgresql instance %q, %s", d.Id(), err)
		}
	}

	if d.HasChange("name") || d.HasChange("remark") {
		payload := basePayload(client, zone)
		payload["InstanceID"] = d.Id()
		name := d.Get("name").(string)
		remark := d.Get("remark").(string)
		payload["Name"] = name
		payload["Remark"] = remark

		if _, err := invoke(client, "UpdateUPgSQLAttribute", payload); err != nil {
			return fmt.Errorf("error on updating postgresql instance attributes %q, %s", d.Id(), err)
		}
	}

	if d.HasChange("password") {
		payload := basePayload(client, zone)
		payload["InstanceID"] = d.Id()
		payload["Password"] = d.Get("password").(string)

		if _, err := invoke(client, "UpdateUPgSQLPassword", payload); err != nil {
			return fmt.Errorf("error on updating postgresql instance password %q, %s", d.Id(), err)
		}
	}

	return resourceUCloudPostgreSQLInstanceRead(d, meta)
}

func resourceUCloudPostgreSQLInstanceDelete(d *schema.ResourceData, meta interface{}) error {
	client, err := clientFromMeta(meta)
	if err != nil {
		return fmt.Errorf("error on getting client when deleting postgresql instance, %s", err)
	}
	zone := d.Get("availability_zone").(string)
	instanceId := d.Id()

	return resource.Retry(10*time.Minute, func() *resource.RetryError {
		instance, err := describeInstanceByID(client, instanceId, zone)
		if err != nil {
			if isNotFoundError(err) {
				return nil
			}
			return resource.NonRetryableError(err)
		}

		state := payloadString(instance, "State")
		if !isStringIn(state, stoppedStates) && !isStringIn(state, failedStates) {
			stopPayload := basePayload(client, zone)
			stopPayload["InstanceID"] = instanceId
			if _, err := invoke(client, "StopUPgSQLInstance", stopPayload); err != nil {
				return resource.RetryableError(fmt.Errorf("error on stopping postgresql instance when deleting %q, %s", instanceId, err))
			}

			stateConf := resource.StateChangeConf{
				Pending:    []string{statusPending},
				Target:     stoppedStates,
				Timeout:    d.Timeout(schema.TimeoutDelete),
				Delay:      3 * time.Second,
				MinTimeout: 2 * time.Second,
				Refresh:    instanceStateRefreshFunc(client, instanceId, zone, stoppedStates),
			}
			if _, err := stateConf.WaitForState(); err != nil {
				return resource.RetryableError(fmt.Errorf("error on waiting for stopping postgresql instance when deleting %q, %s", instanceId, err))
			}
		}

		deletePayload := basePayload(client, zone)
		deletePayload["InstanceID"] = instanceId
		if _, err := invoke(client, "DeleteUPgSQLInstance", deletePayload); err != nil {
			return resource.NonRetryableError(fmt.Errorf("error on deleting postgresql instance %q, %s", instanceId, err))
		}

		if _, err := describeInstanceByID(client, instanceId, zone); err != nil {
			if isNotFoundError(err) {
				return nil
			}
			return resource.NonRetryableError(fmt.Errorf("error on reading postgresql instance when deleting %q, %s", instanceId, err))
		}

		return resource.RetryableError(fmt.Errorf("the specified postgresql instance %q has not been deleted due to unknown error", instanceId))
	})
}

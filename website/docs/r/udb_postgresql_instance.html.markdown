---
subcategory: "UDB"
layout: "ucloud"
page_title: "UCloud: ucloud_udb_postgresql_instance"
description: |-
  Provides a PostgreSQL instance resource.
---

# ucloud_udb_postgresql_instance

Provides a PostgreSQL (UPgSQL) instance resource on the outstanding machine type.

## Example Usage

```hcl
resource "ucloud_udb_postgresql_instance" "example" {
  availability_zone = "cn-bj2-02"
  name              = "tf-example-postgresql"
  db_version        = "postgresql-13.4"
  machine_type      = "o.pgsql2m.medium"
  instance_mode     = "Normal"
  disk_space        = 20
  password          = "2018_UClou"
}
```

## Argument Reference

The following arguments are supported:

* `availability_zone` - (Required, ForceNew) Availability zone where the PostgreSQL instance is located. Such as: "cn-bj2-02". You may refer to [list of availability zone](https://docs.ucloud.cn/api/summary/regionlist)
* `db_version` - (Optional, ForceNew) The PostgreSQL database version, possible values are: `postgresql-9.6`, `postgresql-10.4`, `postgresql-12.8`, `postgresql-13.4`, `postgresql-14.10`, `postgresql-15.7`, `postgresql-16.2`, `postgresql-17.5`, `postgresql-18.3`. (Default: `postgresql-13.4`).
* `machine_type` - (Required) The machine type of the PostgreSQL instance, e.g. `o.pgsql2m.medium` for 2C4G. See `ucloud_udb_postgresql_machine_types` data source for the full list. Changing this triggers a resize (CPU/memory upgrade or downgrade).
* `name` - (Optional) The name of the PostgreSQL instance, which contains 6-63 characters. If not specified, terraform will auto-generate a name beginning with `tf-postgresql-instance`. Changing this updates the instance name in place.
* `password` - (Optional) The admin password for the PostgreSQL instance which should have 8-30 characters. If not specified, terraform will auto-generate a password. Changing this resets the admin password in place.
* `instance_mode` - (Optional, ForceNew) The instance mode, possible values are: `Normal`, `HA`. (Default: `HA`).
* `backup_zone` - (Optional, ForceNew) The availability zone of the standby node for a cross-zone HA instance. If not specified, the standby node stays in `availability_zone`.
* `disk_space` - (Required) The allocated storage size in gigabytes (GB), range from 20 to 32000. Changing this triggers a resize (storage upgrade).
* `port` - (Optional, ForceNew) The port on which the database accepts connections, range from 1024 to 65535. (Default: `5432`).
* `charge_type` - (Optional, ForceNew) The charge type of the instance, possible values are: `Month`, `Year`, `Dynamic`. (Default: `Month`).
* `duration` - (Optional, ForceNew) The duration that you will buy the instance. If not specified, `1` is used at creation; the value is write-only and not read back on import.
* `param_group_id` - (Optional, ForceNew) The ID of the parameter group. If not specified, the default template for the db version is used. See `ucloud_udb_postgresql_parameter_templates` data source.
* `vpc_id` - (Optional, ForceNew) The ID of the VPC linked to the instance. If not defined, the instance uses the default VPC in the current region.
* `subnet_id` - (Optional, ForceNew) The ID of the subnet linked to the instance. If not defined, the instance uses the default subnet in the current region.
* `tag` - (Optional, ForceNew) The tag assigned to the instance. (Default: `Default`).
* `remark` - (Optional) The remark of the instance, up to 255 characters. Changing this updates the remark in place.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - The ID of the PostgreSQL instance, e.g. `upgsql-xxxxxxxx`.
* `private_ip` - The private IP address of the instance.
* `status` - The instance state, e.g. `Running`.
* `cpu` - The number of CPU cores.
* `memory` - The memory size in gigabytes (GB).
* `admin_user` - The administrator account name, usually `root`.
* `create_time` - The creation time of the instance, in RFC3339 format.
* `expire_time` - The expiration time of the instance, in RFC3339 format.
* `modify_time` - The last modification time of the instance, in RFC3339 format.

### Timeouts

The `timeouts` block allows you to specify [timeouts](https://www.terraform.io/docs/configuration/resources.html#operation-timeouts) for certain actions:

* `create` - (Defaults to 30 mins) Used when creating the instance (until it reaches the `Running` state).
* `update` - (Defaults to 30 mins) Used when resizing the instance (until it reaches the `Running` state).
* `delete` - (Defaults to 10 mins) Used when stopping and deleting the instance.

## Import

PostgreSQL instances can be imported using the instance id, e.g.

```shell
$ terraform import ucloud_udb_postgresql_instance.example upgsql-xxxxxxxx
```
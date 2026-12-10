---
subcategory: "UDB"
layout: "ucloud"
page_title: "UCloud: ucloud_udb_postgresql_instances"
description: |-
  Get a list of PostgreSQL instances.
---

# ucloud_udb_postgresql_instances

This data source provides a list of PostgreSQL (UPgSQL) instances owned by the UCloud account in the given region or availability zone.

## Example Usage

```hcl
data "ucloud_udb_postgresql_instances" "example" {
  availability_zone = "cn-bj2-02"
  name_regex        = "^tf-"
}

output "first" {
  value = data.ucloud_udb_postgresql_instances.example.udb_postgresql_instances[0].id
}
```

## Argument Reference

The following arguments are supported:

* `availability_zone` - (Optional) The availability zone to filter instances. If omitted, all zones in the region are listed.
* `ids` - (Optional) A list of instance IDs to filter the results.
* `name_regex` - (Optional) A regex string to filter results by instance name.
* `vpc_id` - (Optional) The ID of the VPC to filter instances.
* `output_file` - (Optional) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `total_count` - Total number of instances that satisfy the condition.
* `udb_postgresql_instances` - A list of instances. Each element contains the following attributes:
  * `id` - The ID of the instance.
  * `name` - The name of the instance.
  * `availability_zone` - The availability zone of the instance.
  * `status` - The state of the instance, e.g. `Running`.
  * `private_ip` - The private IP address of the instance.
  * `port` - The port on which the database accepts connections.
  * `db_version` - The PostgreSQL version identifier, e.g. `postgresql-13.4`.
  * `instance_mode` - The instance mode, `Normal` or `HA`.
  * `machine_type` - The machine type ID, e.g. `o.pgsql2m.medium`.
  * `cpu` - The number of CPU cores.
  * `memory` - The memory size in gigabytes (GB).
  * `disk_space` - The allocated storage size in gigabytes (GB).
  * `vpc_id` - The ID of the VPC linked to the instance.
  * `subnet_id` - The ID of the subnet linked to the instance.
  * `create_time` - The creation time of the instance, in RFC3339 format.
  * `expire_time` - The expiration time of the instance, in RFC3339 format.
---
subcategory: "UDB"
layout: "ucloud"
page_title: "UCloud: ucloud_udb_postgresql_machine_types"
description: |-
  Get a list of PostgreSQL machine types.
---

# ucloud_udb_postgresql_machine_types

This data source provides the PostgreSQL (UPgSQL) machine types available in the given availability zone.

## Example Usage

```hcl
data "ucloud_udb_postgresql_machine_types" "example" {
  availability_zone = "cn-bj2-02"
}

output "first" {
  value = data.ucloud_udb_postgresql_machine_types.example.udb_postgresql_machine_types[0].id
}
```

## Argument Reference

The following arguments are supported:

* `availability_zone` - (Required) The availability zone to query machine types.
* `backup_zone` - (Optional) The standby availability zone for cross-zone HA instances. If omitted, it equals `availability_zone`.
* `output_file` - (Optional) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `total_count` - Total number of machine types.
* `udb_postgresql_machine_types` - A list of machine types. Each element contains the following attributes:
  * `id` - The machine type ID, e.g. `o.pgsql2m.medium`.
  * `cpu` - The number of CPU cores.
  * `memory` - The memory size in gigabytes (GB).
  * `description` - The specification description, e.g. `2C4G`.
  * `group` - The memory ratio group, e.g. `2m` for 1:2.
  * `specification_class` - The specification class, e.g. `O`.
---
subcategory: "UDB"
layout: "ucloud"
page_title: "UCloud: ucloud_udb_postgresql_parameter_templates"
description: |-
  Get a list of PostgreSQL parameter templates.
---

# ucloud_udb_postgresql_parameter_templates

This data source provides the PostgreSQL (UPgSQL) parameter templates (parameter groups) visible to the UCloud account.

## Example Usage

```hcl
data "ucloud_udb_postgresql_parameter_templates" "example" {
  availability_zone = "cn-bj2-02"
  db_version        = "postgresql-13.4"
}

output "default_template" {
  value = data.ucloud_udb_postgresql_parameter_templates.example.udb_postgresql_parameter_templates[0].id
}
```

## Argument Reference

The following arguments are supported:

* `availability_zone` - (Optional) The availability zone to query parameter templates.
* `db_version` - (Optional) The PostgreSQL version to filter templates, e.g. `postgresql-13.4`.
* `name_regex` - (Optional) A regex string to filter results by template name.
* `output_file` - (Optional) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `total_count` - Total number of templates that satisfy the condition.
* `udb_postgresql_parameter_templates` - A list of templates. Each element contains the following attributes:
  * `id` - The parameter group ID, usable as `param_group_id` of `ucloud_udb_postgresql_instance`.
  * `name` - The template name.
  * `db_version` - The PostgreSQL version identifier of the template.
  * `description` - The template description.
  * `modifiable` - Whether the template can be modified. Default templates are not modifiable.
terraform {
  required_providers {
    ucloud = {
      source = "ucloud/ucloud"
    }
  }
}

provider "ucloud" {
  region = var.region
}

# Query the default parameter template for the chosen version
data "ucloud_udb_postgresql_parameter_templates" "default" {
  availability_zone = var.zone
  db_version        = var.db_version
  name_regex        = "默认配置$"
}

# Create a PostgreSQL instance
resource "ucloud_udb_postgresql_instance" "default" {
  availability_zone = var.zone
  name              = "tf-example-postgresql"
  db_version        = var.db_version
  machine_type      = "o.pgsql2m.medium" # 2C4G
  instance_mode     = "Normal"
  disk_space        = 20
  password          = var.instance_password
  param_group_id    = data.ucloud_udb_postgresql_parameter_templates.default.udb_postgresql_parameter_templates[0].id
  charge_type       = "Dynamic"
  tag               = "tf-example"
}
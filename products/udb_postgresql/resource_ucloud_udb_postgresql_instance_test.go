package udb_postgresql_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/helper/resource"
)

func TestAccUCloudPostgreSQLInstance_basic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckPostgreSQLInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: testAccPostgreSQLInstanceConfig,

				Check: resource.ComposeTestCheckFunc(
					testAccCheckPostgreSQLInstanceExists("ucloud_udb_postgresql_instance.foo"),
					resource.TestCheckResourceAttr("ucloud_udb_postgresql_instance.foo", "name", "tf-acc-postgresql-instance-basic"),
					resource.TestCheckResourceAttr("ucloud_udb_postgresql_instance.foo", "db_version", "postgresql-13.4"),
					resource.TestCheckResourceAttr("ucloud_udb_postgresql_instance.foo", "machine_type", "o.pgsql2m.medium"),
					resource.TestCheckResourceAttr("ucloud_udb_postgresql_instance.foo", "instance_mode", "Normal"),
					resource.TestCheckResourceAttr("ucloud_udb_postgresql_instance.foo", "disk_space", "20"),
					resource.TestCheckResourceAttr("ucloud_udb_postgresql_instance.foo", "port", "5432"),
				),
			},
			{
				Config: testAccPostgreSQLInstanceConfigResized,

				Check: resource.ComposeTestCheckFunc(
					testAccCheckPostgreSQLInstanceExists("ucloud_udb_postgresql_instance.foo"),
					resource.TestCheckResourceAttr("ucloud_udb_postgresql_instance.foo", "machine_type", "o.pgsql2m.xlarge"),
					resource.TestCheckResourceAttr("ucloud_udb_postgresql_instance.foo", "disk_space", "30"),
				),
			},
		},
	})
}

func TestAccUCloudPostgreSQLInstance_update(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckPostgreSQLInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: testAccPostgreSQLInstanceConfig,

				Check: resource.ComposeTestCheckFunc(
					testAccCheckPostgreSQLInstanceExists("ucloud_udb_postgresql_instance.foo"),
					resource.TestCheckResourceAttr("ucloud_udb_postgresql_instance.foo", "remark", ""),
				),
			},
			{
				Config: testAccPostgreSQLInstanceConfigUpdated,

				Check: resource.ComposeTestCheckFunc(
					testAccCheckPostgreSQLInstanceExists("ucloud_udb_postgresql_instance.foo"),
					resource.TestCheckResourceAttr("ucloud_udb_postgresql_instance.foo", "name", "tf-acc-postgresql-instance-renamed"),
					resource.TestCheckResourceAttr("ucloud_udb_postgresql_instance.foo", "remark", "tf-acc-remark"),
					resource.TestCheckResourceAttr("ucloud_udb_postgresql_instance.foo", "password", "2019_UClou"),
				),
			},
		},
	})
}

const testAccPostgreSQLInstanceConfig = `
data "ucloud_zones" "default" {}

resource "ucloud_udb_postgresql_instance" "foo" {
  availability_zone = data.ucloud_zones.default.zones[0].id
  name              = "tf-acc-postgresql-instance-basic"
  db_version        = "postgresql-13.4"
  machine_type      = "o.pgsql2m.medium"
  instance_mode     = "Normal"
  disk_space        = 20
  password          = "2018_UClou"
}
`

const testAccPostgreSQLInstanceConfigResized = `
data "ucloud_zones" "default" {}

resource "ucloud_udb_postgresql_instance" "foo" {
  availability_zone = data.ucloud_zones.default.zones[0].id
  name              = "tf-acc-postgresql-instance-basic"
  db_version        = "postgresql-13.4"
  machine_type      = "o.pgsql2m.xlarge"
  instance_mode     = "Normal"
  disk_space        = 30
  password          = "2018_UClou"
}
`

const testAccPostgreSQLInstanceConfigUpdated = `
data "ucloud_zones" "default" {}

resource "ucloud_udb_postgresql_instance" "foo" {
  availability_zone = data.ucloud_zones.default.zones[0].id
  name              = "tf-acc-postgresql-instance-renamed"
  db_version        = "postgresql-13.4"
  machine_type      = "o.pgsql2m.medium"
  instance_mode     = "Normal"
  disk_space        = 20
  password          = "2019_UClou"
  remark            = "tf-acc-remark"
}
`

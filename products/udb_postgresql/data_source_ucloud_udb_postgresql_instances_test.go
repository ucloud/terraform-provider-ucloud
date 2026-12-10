package udb_postgresql_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/helper/resource"
)

func TestAccUCloudPostgreSQLInstances_basic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckPostgreSQLInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: testAccPostgreSQLInstanceConfig + testAccPostgreSQLInstancesDataSourceConfig,

				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.ucloud_udb_postgresql_instances.default", "total_count"),
				),
			},
		},
	})
}

const testAccPostgreSQLInstancesDataSourceConfig = `
data "ucloud_udb_postgresql_instances" "default" {
  availability_zone = data.ucloud_zones.default.zones[0].id
}
`

package udb_postgresql_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/helper/resource"
)

func TestAccUCloudPostgreSQLInstance_import(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckPostgreSQLInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: testAccPostgreSQLInstanceConfig,
			},
			{
				ResourceName:            "ucloud_udb_postgresql_instance.foo",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password"},
			},
		},
	})
}

package udb_postgresql

import (
	"fmt"
	"regexp"

	"github.com/hashicorp/terraform-plugin-sdk/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/helper/validation"
)

func dataSourceUCloudPostgreSQLParameterTemplates() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceUCloudPostgreSQLParameterTemplatesRead,

		Schema: map[string]*schema.Schema{
			"availability_zone": {
				Type:     schema.TypeString,
				Optional: true,
			},

			"db_version": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice(dbVersionList, false),
			},

			"name_regex": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.ValidateRegexp,
			},

			"output_file": {
				Type:     schema.TypeString,
				Optional: true,
			},

			"total_count": {
				Type:     schema.TypeInt,
				Computed: true,
			},

			"udb_postgresql_parameter_templates": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:     schema.TypeString,
							Computed: true,
						},

						"name": {
							Type:     schema.TypeString,
							Computed: true,
						},

						"db_version": {
							Type:     schema.TypeString,
							Computed: true,
						},

						"description": {
							Type:     schema.TypeString,
							Computed: true,
						},

						"modifiable": {
							Type:     schema.TypeBool,
							Computed: true,
						},
					},
				},
			},
		},
	}
}

func dataSourceUCloudPostgreSQLParameterTemplatesRead(d *schema.ResourceData, meta interface{}) error {
	client, err := clientFromMeta(meta)
	if err != nil {
		return fmt.Errorf("error on getting client when reading postgresql parameter templates, %s", err)
	}
	zone := d.Get("availability_zone").(string)

	resp, err := invoke(client, "ListUPgSQLParamTemplate", basePayload(client, zone))
	if err != nil {
		return fmt.Errorf("error on reading postgresql parameter templates, %s", err)
	}

	// ListUPgSQLParamTemplate answers with Data, not DataSet.
	dataSet, _ := resp["Data"].([]interface{})
	var r *regexp.Regexp
	if nameRegex, ok := d.GetOk("name_regex"); ok && nameRegex.(string) != "" {
		r = regexp.MustCompile(nameRegex.(string))
	}
	dbVersion, dbVersionOk := d.GetOk("db_version")

	ids := []string{}
	data := []map[string]interface{}{}
	for _, item := range dataSet {
		m, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		name := payloadString(m, "GroupName")
		version := normalizeDBVersion(payloadString(m, "DBVersion"))
		if r != nil && !r.MatchString(name) {
			continue
		}
		if dbVersionOk && version != dbVersion.(string) {
			continue
		}
		modifiable, _ := m["Modifiable"].(bool)
		id := fmt.Sprintf("%d", payloadInt(m, "GroupID"))
		ids = append(ids, id)
		data = append(data, map[string]interface{}{
			"id":          id,
			"name":        name,
			"db_version":  version,
			"description": payloadString(m, "Description"),
			"modifiable":  modifiable,
		})
	}

	d.SetId(hashStringArray(ids))
	d.Set("total_count", len(data))
	if err := d.Set("udb_postgresql_parameter_templates", data); err != nil {
		return err
	}

	if outputFile, ok := d.GetOk("output_file"); ok && outputFile.(string) != "" {
		writeToFile(outputFile.(string), data)
	}
	return nil
}

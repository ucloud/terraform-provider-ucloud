# UDB PostgreSQL Example

This example creates one UDB PostgreSQL (UPgSQL) instance with the outstanding
(O specification) machine type `o.pgsql2m.medium` (2C4G).

## Usage

```sh
export UCLOUD_PUBLIC_KEY="your-public-key"
export UCLOUD_PRIVATE_KEY="your-private-key"
export UCLOUD_PROJECT_ID="your-project-id"
export TF_VAR_instance_password="YourPassword123"

terraform init
terraform plan
terraform apply
```

Run `terraform destroy` to release the instance when you are done.
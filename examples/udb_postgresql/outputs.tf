output "instance_id" {
  value = ucloud_udb_postgresql_instance.default.id
}

output "private_ip" {
  value = ucloud_udb_postgresql_instance.default.private_ip
}

output "port" {
  value = ucloud_udb_postgresql_instance.default.port
}
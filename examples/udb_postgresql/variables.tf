variable "region" {
  description = "The region to create resources in"
  default     = "cn-bj2"
}

variable "zone" {
  description = "The availability zone to create resources in"
  default     = "cn-bj2-02"
}

variable "db_version" {
  description = "The PostgreSQL database version"
  default     = "postgresql-13.4"
}

variable "instance_password" {
  description = "The admin password of the PostgreSQL instance"
  type        = string
  sensitive   = true
}
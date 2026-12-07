terraform {
  backend "s3" {
    bucket       = "puriy-project-terraform-estado"
    key          = "entornos/prod/terraform.tfstate"
    region       = "sa-east-1"
    encrypt      = true
    kms_key_id   = "alias/puriy-project-terraform-estado"
    use_lockfile = true
  }
}

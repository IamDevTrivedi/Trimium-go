variable "s3_region" {
  description = "Region the bucket is created in. S3_REGION of the API."
  type        = string
}

variable "s3_bucket" {
  description = "Name of the bucket. S3_BUCKET of the API."
  type        = string

  validation {
    condition     = can(regex("^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$", var.s3_bucket))
    error_message = "The bucket name must be 3 to 63 characters of lowercase letters, digits and hyphens, and start and end with a letter or digit."
  }
}

output "aws_access_key_id" {
  description = "Access key id of the IAM user. AWS_ACCESS_KEY_ID of the API."
  value       = aws_iam_access_key.app.id
  sensitive   = true
}

output "aws_secret_access_key" {
  description = "Secret access key of the IAM user. AWS_SECRET_ACCESS_KEY of the API."
  value       = aws_iam_access_key.app.secret
  sensitive   = true
}

output "s3_public_base_url" {
  description = "Address the bucket is read from. S3_PUBLIC_BASE_URL of the API."
  value       = "https://${aws_s3_bucket.app.id}.s3.${var.s3_region}.amazonaws.com"
}

output "s3_endpoint" {
  description = "Custom S3 endpoint, empty for AWS. S3_ENDPOINT of the API."
  value       = ""
}

output "s3_force_path_style" {
  description = "Path style requests, off for AWS. S3_FORCE_PATH_STYLE of the API."
  value       = false
}

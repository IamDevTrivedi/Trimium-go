resource "aws_iam_user" "app" {
  name = "trimium-api"
}

resource "aws_iam_user_policy" "app" {
  name = "s3-access"
  user = aws_iam_user.app.name
  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Sid      = "BucketSetup"
        Effect   = "Allow"
        Action   = ["s3:ListBucket", "s3:PutBucketCORS", "s3:PutLifecycleConfiguration", "s3:PutBucketPolicy"]
        Resource = aws_s3_bucket.app.arn
      },
      {
        Sid      = "Objects"
        Effect   = "Allow"
        Action   = ["s3:DeleteObject", "s3:GetObject", "s3:PutObject"]
        Resource = "${aws_s3_bucket.app.arn}/*"
      }
    ]
  })
}

resource "aws_iam_access_key" "app" {
  user = aws_iam_user.app.name
}

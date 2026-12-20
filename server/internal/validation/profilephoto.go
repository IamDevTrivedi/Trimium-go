package validation

import "fmt"

const (
	MaxProfilePhotoSizeBytes = 2 << 20
	MaxProfilePhotoWidth     = 4096
	MaxProfilePhotoHeight    = 4096
)

// IsValidProfilePhotoSize accepts a byte size from 1 to MaxProfilePhotoSizeBytes.
func IsValidProfilePhotoSize(size int64) bool {
	return size > 0 && size <= MaxProfilePhotoSizeBytes
}

// ProfilePhotoSizeValidationMessage states the IsValidProfilePhotoSize rule.
func ProfilePhotoSizeValidationMessage() string {
	return fmt.Sprintf("Profile photo must be at most %d MiB", MaxProfilePhotoSizeBytes>>20)
}

// IsValidProfilePhotoImage accepts the width and height of an image header that decoded, so each is at least 1.
func IsValidProfilePhotoImage(width, height int) bool {
	return width > 0 && height > 0
}

// ProfilePhotoImageValidationMessage states the IsValidProfilePhotoImage rule.
func ProfilePhotoImageValidationMessage() string {
	return "Profile photo is not a valid image"
}

// IsValidProfilePhotoDimensions accepts a width up to MaxProfilePhotoWidth and a height up to MaxProfilePhotoHeight. Both are at least 1.
func IsValidProfilePhotoDimensions(width, height int) bool {
	return width > 0 && width <= MaxProfilePhotoWidth && height > 0 && height <= MaxProfilePhotoHeight
}

// ProfilePhotoDimensionsValidationMessage states the IsValidProfilePhotoDimensions rule.
func ProfilePhotoDimensionsValidationMessage() string {
	return fmt.Sprintf("Profile photo must be at most %d x %d pixels", MaxProfilePhotoWidth, MaxProfilePhotoHeight)
}

// IsValidProfilePhotoContentType accepts exactly one of the image types a profile photo may declare: image/webp, image/jpeg, image/png.
func IsValidProfilePhotoContentType(contentType string) bool {
	switch contentType {
	case "image/webp", "image/jpeg", "image/png":
		return true
	default:
		return false
	}
}

// ProfilePhotoContentTypeValidationMessage states the IsValidProfilePhotoContentType rule.
func ProfilePhotoContentTypeValidationMessage() string {
	return "Content type must be one of image/webp, image/jpeg, image/png"
}

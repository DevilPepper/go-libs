package request

import (
	"mime/multipart"
)

type FileUploadRequest struct {
	File multipart.FileHeader `form:"file" json:"file" validate:"required"`
}

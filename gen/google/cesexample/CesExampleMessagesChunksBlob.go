package cesexample


type CesExampleMessagesChunksBlob struct {
	// Raw bytes of the blob.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/ces_example#data CesExample#data}
	Data *string `field:"required" json:"data" yaml:"data"`
	// The IANA standard MIME type of the source data.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/ces_example#mime_type CesExample#mime_type}
	MimeType *string `field:"required" json:"mimeType" yaml:"mimeType"`
}


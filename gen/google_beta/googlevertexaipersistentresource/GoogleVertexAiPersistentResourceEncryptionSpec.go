package googlevertexaipersistentresource


type GoogleVertexAiPersistentResourceEncryptionSpec struct {
	// Resource name of the Cloud KMS key used to protect the resource.
	//
	// The Cloud KMS key must be in the same region as the resource. It must have
	// the format
	// 'projects/{project}/locations/{location}/keyRings/{key_ring}/cryptoKeys/{crypto_key}'.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_vertex_ai_persistent_resource#kms_key_name GoogleVertexAiPersistentResource#kms_key_name}
	KmsKeyName *string `field:"required" json:"kmsKeyName" yaml:"kmsKeyName"`
}


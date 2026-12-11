package dataformrepository


type DataformRepositoryGitRemoteSettingsSshAuthenticationConfig struct {
	// Content of a public SSH key to verify an identity of a remote Git host.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/dataform_repository#host_public_key DataformRepository#host_public_key}
	HostPublicKey *string `field:"required" json:"hostPublicKey" yaml:"hostPublicKey"`
	// The name of the Secret Manager secret version to use as a ssh private key for Git operations.
	//
	// Must be in the format projects/* /secrets/* /versions/*.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/dataform_repository#user_private_key_secret_version DataformRepository#user_private_key_secret_version}
	//
	// Note: The above comment contained a comment block ending sequence (* followed by /). We have introduced a space between to prevent syntax errors. Please ignore the space.
	UserPrivateKeySecretVersion *string `field:"required" json:"userPrivateKeySecretVersion" yaml:"userPrivateKeySecretVersion"`
}


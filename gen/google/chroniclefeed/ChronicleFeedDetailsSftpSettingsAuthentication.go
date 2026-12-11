package chroniclefeed


type ChronicleFeedDetailsSftpSettingsAuthentication struct {
	// Password. Used for username and password authentication.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/chronicle_feed#password ChronicleFeed#password}
	Password *string `field:"optional" json:"password" yaml:"password"`
	// Private key. Used for private key authentication.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/chronicle_feed#private_key ChronicleFeed#private_key}
	PrivateKey *string `field:"optional" json:"privateKey" yaml:"privateKey"`
	// Private key passphrase. Used for private key authentication.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/chronicle_feed#private_key_passphrase ChronicleFeed#private_key_passphrase}
	PrivateKeyPassphrase *string `field:"optional" json:"privateKeyPassphrase" yaml:"privateKeyPassphrase"`
	// Username. Used for username and password authentication.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/chronicle_feed#username ChronicleFeed#username}
	Username *string `field:"optional" json:"username" yaml:"username"`
}


package cesapp


type CesAppVpcScSettings struct {
	// The allowed HTTP(s) origins that OpenAPI tools in the App are able to directly call when VPC Service Controls are enabled.
	//
	// These strings
	// must match the origin exactly, including the port if specified. For
	// example, "https://example.com" or "https://example.com:443". This list does
	// not yet apply to Python tools that may make direct HTTP calls.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/ces_app#allowed_origins CesApp#allowed_origins}
	AllowedOrigins *[]*string `field:"optional" json:"allowedOrigins" yaml:"allowedOrigins"`
}


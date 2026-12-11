package computebackendservice


type ComputeBackendServiceLogConfigResponseHeaders struct {
	// The header name to match on for logging.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/compute_backend_service#header_name ComputeBackendService#header_name}
	HeaderName *string `field:"required" json:"headerName" yaml:"headerName"`
}


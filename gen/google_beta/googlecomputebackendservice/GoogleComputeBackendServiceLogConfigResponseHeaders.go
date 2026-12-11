package googlecomputebackendservice


type GoogleComputeBackendServiceLogConfigResponseHeaders struct {
	// The header name to match on for logging.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_compute_backend_service#header_name GoogleComputeBackendService#header_name}
	HeaderName *string `field:"required" json:"headerName" yaml:"headerName"`
}


package computeregionbackendservice


type ComputeRegionBackendServiceLogConfigResponseHeaders struct {
	// The header name to match on for logging.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/compute_region_backend_service#header_name ComputeRegionBackendService#header_name}
	HeaderName *string `field:"required" json:"headerName" yaml:"headerName"`
}


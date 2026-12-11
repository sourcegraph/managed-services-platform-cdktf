package googlecomputefuturereservation


type GoogleComputeFutureReservationParams struct {
	// Resource manager tags to be bound to the future reservation.
	//
	// Tag keys and values have the
	// same definition as resource manager tags. Keys must be in the format tagKeys/{tag_key_id},
	// and values are in the format tagValues/456.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_compute_future_reservation#resource_manager_tags GoogleComputeFutureReservation#resource_manager_tags}
	ResourceManagerTags *map[string]*string `field:"optional" json:"resourceManagerTags" yaml:"resourceManagerTags"`
}


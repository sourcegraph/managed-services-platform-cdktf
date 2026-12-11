package googlevectorsearchdataobject


type GoogleVectorSearchDataObjectVectorsDense struct {
	// The float values of the dense vector.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_vector_search_data_object#values GoogleVectorSearchDataObject#values}
	Values *[]*float64 `field:"required" json:"values" yaml:"values"`
}


package googlebiglakeicebergcatalog


type GoogleBiglakeIcebergCatalogFederatedCatalogOptionsRefreshOptionsRefreshScope struct {
	// A list of namespace filters to limit which namespaces are synchronized from the remote catalog.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_biglake_iceberg_catalog#namespace_filters GoogleBiglakeIcebergCatalog#namespace_filters}
	NamespaceFilters *[]*string `field:"optional" json:"namespaceFilters" yaml:"namespaceFilters"`
}


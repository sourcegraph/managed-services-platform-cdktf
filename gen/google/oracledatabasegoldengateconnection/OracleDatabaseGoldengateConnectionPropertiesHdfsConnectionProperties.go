package oracledatabasegoldengateconnection


type OracleDatabaseGoldengateConnectionPropertiesHdfsConnectionProperties struct {
	// The content of the Hadoop Distributed File System configuration file (core-site.xml).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/oracle_database_goldengate_connection#core_site_xml OracleDatabaseGoldengateConnection#core_site_xml}
	CoreSiteXml *string `field:"optional" json:"coreSiteXml" yaml:"coreSiteXml"`
	// The technology type of HdfsConnection.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/oracle_database_goldengate_connection#technology_type OracleDatabaseGoldengateConnection#technology_type}
	TechnologyType *string `field:"optional" json:"technologyType" yaml:"technologyType"`
}


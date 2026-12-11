package oracledatabasegoldengateconnectionassignment


type OracleDatabaseGoldengateConnectionAssignmentProperties struct {
	// The GoldengateConnection resource to be assigned. Format: projects/{project}/locations/{location}/goldengateConnections/{goldengate_connection}.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/oracle_database_goldengate_connection_assignment#goldengate_connection OracleDatabaseGoldengateConnectionAssignment#goldengate_connection}
	GoldengateConnection *string `field:"required" json:"goldengateConnection" yaml:"goldengateConnection"`
	// The GoldenGateDeployment to assign the connection to. Format: projects/{project}/locations/{location}/goldengateDeployments/{goldengate_deployment}.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/oracle_database_goldengate_connection_assignment#goldengate_deployment OracleDatabaseGoldengateConnectionAssignment#goldengate_deployment}
	GoldengateDeployment *string `field:"required" json:"goldengateDeployment" yaml:"goldengateDeployment"`
}


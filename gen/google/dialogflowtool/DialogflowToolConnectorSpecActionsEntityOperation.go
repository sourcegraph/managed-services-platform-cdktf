package dialogflowtool


type DialogflowToolConnectorSpecActionsEntityOperation struct {
	// ID of the entity.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/dialogflow_tool#entity_id DialogflowTool#entity_id}
	EntityId *string `field:"required" json:"entityId" yaml:"entityId"`
	// The operation to perform on the entity. Possible values: ["LIST", "GET", "CREATE", "UPDATE", "DELETE"].
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/dialogflow_tool#operation DialogflowTool#operation}
	Operation *string `field:"required" json:"operation" yaml:"operation"`
}


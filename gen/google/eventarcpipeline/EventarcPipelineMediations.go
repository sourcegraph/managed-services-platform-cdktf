package eventarcpipeline


type EventarcPipelineMediations struct {
	// transformation block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/eventarc_pipeline#transformation EventarcPipeline#transformation}
	Transformation *EventarcPipelineMediationsTransformation `field:"optional" json:"transformation" yaml:"transformation"`
}


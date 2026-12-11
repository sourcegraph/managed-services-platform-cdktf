package googlevertexaireasoningengine


type GoogleVertexAiReasoningEngineSpecBuildSpec struct {
	// Optional. The resource name of the Cloud Build WorkerPool to use for the build.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_vertex_ai_reasoning_engine#worker_pool GoogleVertexAiReasoningEngine#worker_pool}
	WorkerPool *string `field:"optional" json:"workerPool" yaml:"workerPool"`
}


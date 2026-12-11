package vertexairagfile


type VertexAiRagFileRagFileTransformationConfigRagFileChunkingConfigFixedLengthChunking struct {
	// The overlap between chunks.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_rag_file#chunk_overlap VertexAiRagFile#chunk_overlap}
	ChunkOverlap *float64 `field:"optional" json:"chunkOverlap" yaml:"chunkOverlap"`
	// The size of the chunks.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_rag_file#chunk_size VertexAiRagFile#chunk_size}
	ChunkSize *float64 `field:"optional" json:"chunkSize" yaml:"chunkSize"`
}


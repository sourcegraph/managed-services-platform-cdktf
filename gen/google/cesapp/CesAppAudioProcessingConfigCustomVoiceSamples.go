package cesapp


type CesAppAudioProcessingConfigCustomVoiceSamples struct {
	// Consent audio for voice cloning.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/ces_app#consent_audio_gcs_uri CesApp#consent_audio_gcs_uri}
	ConsentAudioGcsUri *string `field:"optional" json:"consentAudioGcsUri" yaml:"consentAudioGcsUri"`
	// The user-defined name for the custom voice sample.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/ces_app#name CesApp#name}
	Name *string `field:"optional" json:"name" yaml:"name"`
	// Text for synthesizing preview audio for custom voice.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/ces_app#preview_text CesApp#preview_text}
	PreviewText *string `field:"optional" json:"previewText" yaml:"previewText"`
	// Natural language instructions for voice style, tone, pacing, or pronunciation.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/ces_app#voice_instruction CesApp#voice_instruction}
	VoiceInstruction *string `field:"optional" json:"voiceInstruction" yaml:"voiceInstruction"`
	// The Cloud Storage URI to the audio sample for voice cloning.
	//
	// The
	// audio sample should be a mono-channel, 24kHz WAV file.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/ces_app#voice_sample_gcs_uri CesApp#voice_sample_gcs_uri}
	VoiceSampleGcsUri *string `field:"optional" json:"voiceSampleGcsUri" yaml:"voiceSampleGcsUri"`
}


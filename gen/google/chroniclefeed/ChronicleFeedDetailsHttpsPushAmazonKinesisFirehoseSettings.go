package chroniclefeed


type ChronicleFeedDetailsHttpsPushAmazonKinesisFirehoseSettings struct {
	// Delimiter to split on for the feed.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/chronicle_feed#split_delimiter ChronicleFeed#split_delimiter}
	SplitDelimiter *string `field:"optional" json:"splitDelimiter" yaml:"splitDelimiter"`
}


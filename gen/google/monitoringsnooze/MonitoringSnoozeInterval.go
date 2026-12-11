package monitoringsnooze


type MonitoringSnoozeInterval struct {
	// The end of the time interval.
	//
	// A timestamp in RFC3339 UTC "Zulu" format, with nanosecond resolution and
	// up to nine fractional digits. Examples: "2014-10-02T15:01:23Z" and
	// "2014-10-02T15:01:23.045123456Z".
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/monitoring_snooze#end_time MonitoringSnooze#end_time}
	EndTime *string `field:"required" json:"endTime" yaml:"endTime"`
	// The beginning of the time interval.
	//
	// The default value for the start time
	// is the end time. The start time must not be later than the end time.
	// A timestamp in RFC3339 UTC "Zulu" format, with nanosecond resolution and
	// up to nine fractional digits. Examples: "2014-10-02T15:01:23Z" and
	// "2014-10-02T15:01:23.045123456Z".
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/monitoring_snooze#start_time MonitoringSnooze#start_time}
	StartTime *string `field:"optional" json:"startTime" yaml:"startTime"`
}


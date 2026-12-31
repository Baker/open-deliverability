package models

import "testing"

func TestBlocklistTargetMarkerMethods(t *testing.T) {
	(&MonitoredDomain{}).blocklistTarget()
	(&MonitoredIP{}).blocklistTarget()
}

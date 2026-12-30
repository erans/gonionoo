package gonionoo

import (
	"encoding/json"
	"testing"
)

var fingerprint = "00045153816F644E78AD61BD2EDEFC7DA28587A4"
var maxLimitForTest = "100"

func TestGetSummaryNoQuery(t *testing.T) {
	summary, _, err := GetSummary(nil, "")
	if err != nil {
		t.Error(err)
	}

	if summary == nil {
		t.Error("We didn't get a result, even though we should have")
	}
}

func TestGetSummaryInvalidQueryParameter(t *testing.T) {
	_, _, err := GetSummary(map[string]string{"invalidParameter": "invalidValue"}, "")
	if err == nil {
		t.Error(err)
	}
}

func TestGetSummaryWithFingerprintQueryParameter(t *testing.T) {
	// We are using the fingerprint of a currently running relay (fetched live from the API)
	// a very solid running Tor node
	summary, _, err := GetSummary(map[string]string{"lookup": fingerprint}, "")
	if err != nil {
		t.Error(err)
	}

	if summary == nil {
		t.Errorf("Failed to get a summary object")
	}

	if len(summary.Relays) < 1 {
		t.Errorf("Got response, but got no relays")
	}

	if summary.Relays[0].Fingerprint != fingerprint {
		t.Errorf("Got response but result finger print '%s' does not equal expected finger print '%s'", summary.Relays[0].Fingerprint, fingerprint)
	}
}

func TestGetDetailsNoQuery(t *testing.T) {
	details, _, err := GetDetails(map[string]string{"limit": maxLimitForTest}, "")
	if err != nil {
		t.Error(err)
	}

	if details == nil {
		t.Errorf("Failed to get details object")
	}

	if len(details.Relays) < 1 {
		t.Errorf("Got response, but got no relays")
	}
}

func TestGetDetailsWithFingerprintQueryParameter(t *testing.T) {
	details, _, err := GetDetails(map[string]string{"lookup": fingerprint}, "")
	if err != nil {
		t.Error(err)
	}

	if details == nil {
		t.Errorf("Failed to get details object")
	}

	if len(details.Relays) < 1 {
		t.Errorf("Got response, but got no relays")
	}

	if details.Relays[0].Fingerprint != fingerprint {
		t.Errorf("Got response but result finger print '%s' does not equal expected finger print '%s'", details.Relays[0].Fingerprint, fingerprint)
	}
}

func TestGetBandwidthWithFingerprintQueryParameter(t *testing.T) {
	bandwidth, _, err := GetBandwidth(map[string]string{"lookup": fingerprint}, "")
	if err != nil {
		t.Error(err)
	}

	if bandwidth == nil {
		t.Errorf("Failed to get bandwidth object")
	}

	if len(bandwidth.Relays) < 1 {
		t.Errorf("Got response, but got no relays")
	}

	if bandwidth.Relays[0].Fingerprint != fingerprint {
		t.Errorf("Got response but result finger print '%s' does not equal expected finger print '%s'", bandwidth.Relays[0].Fingerprint, fingerprint)
	}
}

func TestGetWeightsWithFingerprintQueryParameter(t *testing.T) {
	weights, _, err := GetWeights(map[string]string{"lookup": fingerprint}, "")
	if err != nil {
		t.Error(err)
	}

	if weights == nil {
		t.Errorf("Failed to get weights object")
	}

	if len(weights.Relays) < 1 {
		t.Errorf("Got response, but got no relays")
	}

	if weights.Relays[0].Fingerprint != fingerprint {
		t.Errorf("Got response but result finger print '%s' does not equal expected finger print '%s'", weights.Relays[0].Fingerprint, fingerprint)
	}
}

func TestGetClientsNoQuery(t *testing.T) {
	clients, _, err := GetClients(map[string]string{"limit": maxLimitForTest}, "")
	if err != nil {
		t.Error(err)
	}

	if clients == nil {
		t.Errorf("Failed to get clients object")
	}

	if len(clients.Bridges) < 1 {
		t.Errorf("Got response, but got no bridges")
	}
}

func TestGetUptimeNoQuery(t *testing.T) {
	uptime, _, err := GetUptime(map[string]string{"limit": maxLimitForTest}, "")
	if err != nil {
		t.Error(err)
	}

	if uptime == nil {
		t.Errorf("Failed to get uptime object")
	}

	if len(uptime.Relays) < 1 {
		t.Errorf("Got response, but got no relays")
	}
}

func TestValidatMethodNoMethod(t *testing.T) {
	err := validateMethod("")
	if err == nil {
		t.Errorf("validateMethod with no method didn't return an error")
	}
}

func TestValidatMethodUnknownMethod(t *testing.T) {
	err := validateMethod("Unknown")
	if err == nil {
		t.Errorf("validateMethod with an unknown method didn't return an error")
	}
}

func TestExecuteRequestWithUnknownMethod(t *testing.T) {
	var result = new(Uptime)
	_, err := executeRequest("Unknown", nil, "", &result)
	if err == nil {
		t.Errorf("executeRequest with an unknown method didn't return an error")
	}
}

func TestDetailsCrossVersionFields(t *testing.T) {
	var v61 Details
	if err := json.Unmarshal([]byte(`{"version":"6.1","build_revision":"abc","relays":[{"fingerprint":"f","as_number":"AS1","host_name":"a.tor","platform":"Tor 0.3","version":"0.3.3.9","recommended_version":true}]}`), &v61); err != nil {
		t.Fatal(err)
	}
	if v61.BuildVersion != "abc" {
		t.Errorf("build_revision not decoded: %q", v61.BuildVersion)
	}
	r := v61.Relays[0]
	if r.ASNumber != "AS1" || r.HostName != "a.tor" || r.Platform != "Tor 0.3" || r.Version != "0.3.3.9" || !r.RecommendedVersion {
		t.Errorf("v6.1 fields not decoded: %+v", r)
	}

	var v8 Details
	if err := json.Unmarshal([]byte(`{"version":"8.3","relays":[{"fingerprint":"f","as":"AS1","overload_general_timestamp":1600000000,"family_cert":"c","family_ids":["x"]}],"bridges":[{"hashed_fingerprint":"h","blocklist":["cn"],"bridgedb_distributor":"https","recommended_version":false}]}`), &v8); err != nil {
		t.Fatal(err)
	}
	if v8.Relays[0].AS != "AS1" || v8.Relays[0].OverloadGeneralTimestamp != 1600000000 || v8.Relays[0].FamilyCert != "c" || len(v8.Relays[0].FamilyIDs) != 1 {
		t.Errorf("v8 relay fields not decoded: %+v", v8.Relays[0])
	}
	if b := v8.Bridges[0]; len(b.Blocklist) != 1 || b.BridgedBDistributor != "https" || b.RecommendedVersion {
		t.Errorf("v8 bridge fields not decoded: %+v", b)
	}
}

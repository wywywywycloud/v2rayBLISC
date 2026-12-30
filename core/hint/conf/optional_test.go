package conf

import (
	"encoding/json"
	"testing"
)

func TestOptionalOutboundKeepsTagAndDoesNotAffectOtherRoutes(t *testing.T) {
	raw := []byte(`{"outbounds":[{"tag":"broken","protocol":"invalid","optional":true},{"tag":"valid","protocol":"freedom","optional":true},{"tag":"manual","protocol":"invalid"}]}`)
	got, _, err := stripCustom(raw)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Outbounds []struct{ Tag, Protocol string }
	}
	if err := json.Unmarshal(got, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Outbounds) != 3 || doc.Outbounds[0].Tag != "broken" || doc.Outbounds[0].Protocol != "blackhole" ||
		doc.Outbounds[1].Protocol != "freedom" || doc.Outbounds[2].Protocol != "invalid" {
		t.Fatalf("unexpected replacement: %s", got)
	}
}

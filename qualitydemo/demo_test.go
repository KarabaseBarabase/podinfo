package qualitydemo

import "testing"

func TestQualityGate(t *testing.T) {
    t.Fatal("Demonstration: release must be blocked")
}

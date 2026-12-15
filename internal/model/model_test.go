package model

import (
	"encoding/json"
	"math"
	"os"
	"testing"
)

func TestPythonReferencePredictions(t *testing.T) {
	p, err := Load("../../model/artifacts/fraud_model.json")
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile("../../model/artifacts/python_reference.json")
	if err != nil {
		t.Fatal(err)
	}
	var refs []struct {
		Input       Input   `json:"input"`
		Probability float64 `json:"probability"`
	}
	if err = json.Unmarshal(b, &refs); err != nil {
		t.Fatal(err)
	}
	for _, r := range refs {
		got, e := p.Predict(r.Input)
		if e != nil {
			t.Fatal(e)
		}
		if math.Abs(got.FraudProbability-r.Probability) > 1e-8 {
			t.Errorf("probability mismatch: got %.12f want %.12f", got.FraudProbability, r.Probability)
		}
	}
}
func TestRejectsInvalidInput(t *testing.T) {
	p, e := Load("../../model/artifacts/fraud_model.json")
	if e != nil {
		t.Fatal(e)
	}
	for _, in := range []Input{{Amount: -1}, {CountryRisk: 1.1}, {TransactionsLastHour: -1}, {AccountAgeDays: 40000}} {
		if _, e = p.Predict(in); e == nil {
			t.Errorf("expected rejection: %+v", in)
		}
	}
}

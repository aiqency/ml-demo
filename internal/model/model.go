package model

import (
	"encoding/json"
	"errors"
	"math"
	"os"
)

var ErrInvalidInput = errors.New("invalid transaction input")

type Artifact struct {
	Version      string    `json:"model_version"`
	Features     []string  `json:"feature_names"`
	Coefficients []float64 `json:"coefficients"`
	Intercept    float64   `json:"intercept"`
	Mean         []float64 `json:"mean"`
	Scale        []float64 `json:"scale"`
	Threshold    float64   `json:"threshold"`
}

type Input struct {
	Amount               float64 `json:"amount"`
	CountryRisk          float64 `json:"country_risk"`
	TransactionsLastHour int     `json:"transactions_last_hour"`
	AccountAgeDays       int     `json:"account_age_days"`
}

type Result struct {
	Fraud            bool    `json:"fraud"`
	FraudProbability float64 `json:"fraud_probability"`
	ModelVersion     string  `json:"model_version"`
}

type Predictor struct{ artifact Artifact }

func Load(path string) (*Predictor, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var a Artifact
	if err := json.Unmarshal(b, &a); err != nil {
		return nil, err
	}
	if err := validate(a); err != nil {
		return nil, err
	}
	return &Predictor{artifact: a}, nil
}

func validate(a Artifact) error {
	wantFeatures := []string{"amount", "country_risk", "transactions_last_hour", "account_age_days"}
	if a.Version == "" || len(a.Features) != len(wantFeatures) || len(a.Coefficients) != 4 || len(a.Mean) != 4 || len(a.Scale) != 4 || a.Threshold <= 0 || a.Threshold >= 1 || math.IsNaN(a.Threshold) || math.IsInf(a.Threshold, 0) || math.IsNaN(a.Intercept) || math.IsInf(a.Intercept, 0) {
		return errors.New("invalid model artifact shape or metadata")
	}
	for i := range wantFeatures {
		if a.Features[i] != wantFeatures[i] || math.IsNaN(a.Coefficients[i]) || math.IsInf(a.Coefficients[i], 0) || math.IsNaN(a.Mean[i]) || math.IsInf(a.Mean[i], 0) || a.Scale[i] <= 0 || math.IsNaN(a.Scale[i]) || math.IsInf(a.Scale[i], 0) {
			return errors.New("invalid feature order or model parameter")
		}
	}
	return nil
}

func New(a Artifact) (*Predictor, error) {
	if err := validate(a); err != nil {
		return nil, err
	}
	return &Predictor{artifact: a}, nil
}

func (p *Predictor) Version() string { return p.artifact.Version }
func (p *Predictor) Predict(in Input) (Result, error) {
	if math.IsNaN(in.Amount) || math.IsInf(in.Amount, 0) || math.IsNaN(in.CountryRisk) || math.IsInf(in.CountryRisk, 0) || in.Amount < 0 || in.Amount > 1e9 || in.CountryRisk < 0 || in.CountryRisk > 1 || in.TransactionsLastHour < 0 || in.TransactionsLastHour > 10000 || in.AccountAgeDays < 0 || in.AccountAgeDays > 36500 {
		return Result{}, ErrInvalidInput
	}
	x := []float64{in.Amount, in.CountryRisk, float64(in.TransactionsLastHour), float64(in.AccountAgeDays)}
	z := 0.0
	for i := range x {
		z += ((x[i] - p.artifact.Mean[i]) / p.artifact.Scale[i]) * p.artifact.Coefficients[i]
	}
	z += p.artifact.Intercept
	prob := 1.0 / (1.0 + math.Exp(-z))
	return Result{Fraud: prob >= p.artifact.Threshold, FraudProbability: prob, ModelVersion: p.artifact.Version}, nil
}

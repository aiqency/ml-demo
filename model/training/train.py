#!/usr/bin/env python3
"""Train a deterministic synthetic fraud classifier and export Go parameters."""
import json
from pathlib import Path
import numpy as np
from sklearn.linear_model import LogisticRegression
from sklearn.preprocessing import StandardScaler

FEATURES = ["amount", "country_risk", "transactions_last_hour", "account_age_days"]
VERSION = "1.0.0"

def main():
    rng = np.random.default_rng(42)
    n = 12000
    amount = rng.lognormal(5.0, 1.1, n).clip(1, 50000)
    risk = rng.beta(2, 3, n)
    velocity = rng.poisson(2.2, n).clip(0, 30)
    age = rng.integers(1, 3650, n)
    logit = -5.0 + amount / 5500 + 3.2 * risk + .38 * velocity - age / 1800
    probability = 1 / (1 + np.exp(-logit))
    y = rng.binomial(1, probability)
    X = np.column_stack([amount, risk, velocity, age])
    scaler = StandardScaler()
    scaled = scaler.fit_transform(X)
    clf = LogisticRegression(max_iter=1000, random_state=42).fit(scaled, y)
    artifact = {"model_version": VERSION, "feature_names": FEATURES,
                "coefficients": clf.coef_[0].tolist(), "intercept": float(clf.intercept_[0]),
                "mean": scaler.mean_.tolist(), "scale": scaler.scale_.tolist(), "threshold": 0.5}
    root = Path(__file__).resolve().parents[2]
    out = root / "artifacts" / "fraud_model.json"
    out.parent.mkdir(parents=True, exist_ok=True)
    out.write_text(json.dumps(artifact, indent=2) + "\n")
    examples = [[5000, .9, 8, 12], [100, .1, 1, 1200], [25000, .8, 15, 2], [900, .5, 3, 400]]
    reference = [{"input": dict(zip(FEATURES, row)), "probability": float(clf.predict_proba(scaler.transform([row]))[0, 1])} for row in examples]
    (root / "artifacts" / "python_reference.json").write_text(json.dumps(reference, indent=2) + "\n")
    print(f"wrote {out}")

if __name__ == "__main__": main()

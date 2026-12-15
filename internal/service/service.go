package service

import "github.com/aiqency/ml-demo/internal/model"

type Predictor interface {
	Predict(model.Input) (model.Result, error)
}
type Service struct{ model Predictor }

func New(p Predictor) *Service                                  { return &Service{model: p} }
func (s *Service) Predict(in model.Input) (model.Result, error) { return s.model.Predict(in) }

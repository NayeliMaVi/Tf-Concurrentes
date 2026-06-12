package ml

// LinearModel is a placeholder linear regression model.
type LinearModel struct {
	Weights []float64
	Bias    float64
}

// NewLinearModel creates a model with the requested number of features.
func NewLinearModel(featureCount int) LinearModel {
	return LinearModel{
		Weights: make([]float64, featureCount),
	}
}

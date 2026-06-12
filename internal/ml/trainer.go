package ml

// TrainParallel is a placeholder for future concurrent training.
func TrainParallel(samples []Sample, workers int) LinearModel {
	featureCount := 0
	if len(samples) > 0 {
		featureCount = len(samples[0].Features)
	}

	return NewLinearModel(featureCount)
}

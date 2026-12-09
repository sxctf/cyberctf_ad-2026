package idem

import resultsv1 "nii-portal/gen/go/nii/results/v1"

func resolve(c *Cache, userID, key string) (*resultsv1.Experiment, bool) {
	return c.get(c.byKey, key)
}

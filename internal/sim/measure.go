package sim

// StageNames lists the stages a village goes through, the first one first.
func StageNames() (names []string) {
	for _, s := range stages {
		names = append(names, s.name)
	}
	return names
}

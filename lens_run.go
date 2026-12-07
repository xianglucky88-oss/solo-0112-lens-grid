package main

func run(in Input) (Result, error) {
	normalizeEdgeAliases(&in)
	if err := validate(in); err != nil {
		return Result{}, err
	}
	if in.Edges != nil && len(in.Edges.Groups) > 0 {
		return runEdge(in)
	}
	c, err := correct(in)
	if err != nil {
		return Result{}, err
	}
	return report(in, c), nil
}

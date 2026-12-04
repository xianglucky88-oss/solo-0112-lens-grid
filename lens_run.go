package main

func run(in Input) (Result, error) {
	if err := validate(in); err != nil {
		return Result{}, err
	}
	c, err := correct(in)
	if err != nil {
		return Result{}, err
	}
	return report(in, c), nil
}

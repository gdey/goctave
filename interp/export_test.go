package interp

// SetCompileOff turns compiled statements off (true) or on, for tests.
func SetCompileOff(off bool) { compileOff = off }

// HasScalarForm reports whether the built-in name has a scalar form.
func (in *Interp) HasScalarForm(name string) bool { return in.scalarFns[name] != nil }

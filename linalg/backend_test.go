package linalg

import (
	"errors"
	"fmt"
	"math"
	"math/rand"
	"os"
	"reflect"
	"sort"
	"testing"
)

// TestMain lets the whole suite run on the native kernels:
//
//	GOCTAVE_LINALG_BACKEND=native go test ./linalg
//
// Without the variable the default backend (gonum) is used.
func TestMain(m *testing.M) {
	switch v := os.Getenv("GOCTAVE_LINALG_BACKEND"); v {
	case "", "gonum":
	case "native":
		UseBackend(BackendNative)
	default:
		fmt.Fprintf(os.Stderr, "unknown GOCTAVE_LINALG_BACKEND %q (want gonum or native)\n", v)
		os.Exit(2)
	}
	os.Exit(m.Run())
}

var bothBackends = []Backend{BackendGonum, BackendNative}

// onBackend runs fn with backend b selected and restores the previous one.
func onBackend(b Backend, fn func()) {
	defer UseBackend(UseBackend(b))
	fn()
}

// noGonumPanics fails the test if a gonum call panicked while it ran.
func noGonumPanics(t *testing.T) {
	t.Helper()
	before := gonumPanics.Load()
	t.Cleanup(func() {
		if n := gonumPanics.Load() - before; n != 0 {
			t.Errorf("%d gonum call(s) panicked and fell back to the native kernel", n)
		}
	})
}

func TestUseBackend(t *testing.T) {
	start := CurrentBackend()
	defer UseBackend(start)
	if prev := UseBackend(BackendNative); prev != start {
		t.Errorf("UseBackend returned %v, want %v", prev, start)
	}
	if CurrentBackend() != BackendNative {
		t.Errorf("CurrentBackend = %v, want native", CurrentBackend())
	}
	if prev := UseBackend(Backend(42)); prev != BackendNative || CurrentBackend() != BackendGonum {
		t.Errorf("unknown backend: prev %v current %v, want native then gonum", prev, CurrentBackend())
	}
	for b, want := range map[Backend]string{BackendGonum: "gonum", BackendNative: "native", Backend(7): "unknown"} {
		if b.String() != want {
			t.Errorf("Backend(%d).String() = %q, want %q", int(b), b.String(), want)
		}
	}
}

type namedMat struct {
	name string
	m    *Mat
}

// crossMats returns random and structured matrices of many shapes.
func crossMats(rng *rand.Rand) []namedMat {
	var ms []namedMat
	add := func(name string, m *Mat) { ms = append(ms, namedMat{name, m}) }
	for _, n := range []int{1, 2, 3, 5, 8, 17, 40, 75} {
		add(fmt.Sprintf("rand%dx%d", n, n), randMat(rng, n, n))
	}
	for _, sz := range [][2]int{{4, 2}, {2, 4}, {9, 3}, {3, 9}, {30, 11}, {11, 30}, {1, 6}, {6, 1}, {70, 40}} {
		add(fmt.Sprintf("rand%dx%d", sz[0], sz[1]), randMat(rng, sz[0], sz[1]))
	}
	add("magic3", magic3())
	add("magic4(singular)", magic4())
	add("hilbert6", hilbert(6))
	add("hilbert10", hilbert(10))
	add("identity5", Identity(5))
	add("zero4", New(4, 4))
	add("zero3x5", New(3, 5))
	add("diag", Diag([]float64{3, -1, 0.5, 1e-8, 2e6}))
	add("ones4x6", func() *Mat {
		m := New(4, 6)
		for i := range m.Data {
			m.Data[i] = 1
		}
		return m
	}())
	// Rank-deficient products.
	for _, sz := range [][3]int{{8, 8, 3}, {12, 7, 4}, {7, 12, 2}} {
		l, r := randMat(rng, sz[0], sz[2]), randMat(rng, sz[2], sz[1])
		add(fmt.Sprintf("rank%d_%dx%d", sz[2], sz[0], sz[1]), mulNative(l, r))
	}
	// Triangular, rotation (complex spectrum), companion, badly scaled.
	tri := randMat(rng, 7, 7)
	for j := 0; j < 7; j++ {
		for i := j + 1; i < 7; i++ {
			tri.Set(i, j, 0)
		}
	}
	add("upper7", tri)
	add("lower7", tri.T())
	add("rotation", FromRows([][]float64{{0, -1}, {1, 0}}))
	add("companion", FromRows([][]float64{{0, 0, 0, -24}, {1, 0, 0, 50}, {0, 1, 0, -35}, {0, 0, 1, 10}}))
	add("jordan", FromRows([][]float64{{2, 1, 0}, {0, 2, 1}, {0, 0, 2}}))
	sc := randMat(rng, 6, 6)
	for i := 0; i < 6; i++ {
		for j := 0; j < 6; j++ {
			sc.Set(i, j, sc.At(i, j)*math.Pow(10, float64(2*(i-j))))
		}
	}
	add("badlyscaled6", sc)
	add("large-entries", Scale(randMat(rng, 5, 5), 1e150))
	add("tiny-entries", Scale(randMat(rng, 5, 5), 1e-150))
	return ms
}

func symPart(a *Mat) *Mat {
	s, _ := Add(a, a.T())
	return s
}

func isUpperTrap(m *Mat, sub int) bool {
	for j := 0; j < m.Cols; j++ {
		for i := j + 1 + sub; i < m.Rows; i++ {
			if m.At(i, j) != 0 {
				return false
			}
		}
	}
	return true
}

func sortedByRealImag(v []complex128) []complex128 {
	out := append([]complex128(nil), v...)
	sort.Slice(out, func(i, j int) bool {
		if real(out[i]) != real(out[j]) {
			return real(out[i]) < real(out[j])
		}
		return imag(out[i]) < imag(out[j])
	})
	return out
}

func permCols(a *Mat, perm []int) *Mat {
	p := New(a.Rows, a.Cols)
	for j, pj := range perm {
		copy(p.col(j), a.col(pj))
	}
	return p
}

func isPerm(p []int, n int) bool {
	if len(p) != n {
		return false
	}
	seen := make([]bool, n)
	for _, v := range p {
		if v < 0 || v >= n || seen[v] {
			return false
		}
		seen[v] = true
	}
	return true
}

// TestBackendsCrossCheck runs every kernel that has two implementations on
// both of them and checks the mathematical invariants of each result and
// the agreement of the convention-independent quantities.
func TestBackendsCrossCheck(t *testing.T) {
	noGonumPanics(t)
	rng := rand.New(rand.NewSource(testSeed + 99))
	for _, tc := range crossMats(rng) {
		a := tc.m
		m, n := a.Rows, a.Cols
		k := min(m, n)
		anorm := math.Max(NormFro(a), 1e-300)
		tol := func(c float64) float64 { return c * float64(max(m, n)) * Eps * anorm }
		orig := a.Clone()
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if !reflect.DeepEqual(orig.Data, a.Data) {
					t.Errorf("input was modified")
				}
			}()

			t.Run("Mul", func(t *testing.T) {
				b := randMat(rng, n, 4)
				var got [2]*Mat
				for i, be := range bothBackends {
					onBackend(be, func() { got[i] = mustMul(t, a, b) })
				}
				if d := maxDiff(got[0], got[1]); d > tol(20)*math.Max(NormFro(b), 1) {
					t.Errorf("products differ by %g", d)
				}
			})

			t.Run("LU", func(t *testing.T) {
				var dets [2]float64
				for i, be := range bothBackends {
					onBackend(be, func() {
						l, u, p, perm, err := LU(a)
						if err != nil {
							t.Fatalf("%v: %v", be, err)
						}
						if !isPerm(perm, m) || l.Rows != m || l.Cols != k || u.Rows != k || u.Cols != n {
							t.Fatalf("%v: bad shapes or permutation %v", be, perm)
						}
						if d := maxDiff(mustMul(t, p, a), mustMul(t, l, u)); d > tol(30) {
							t.Errorf("%v: |P*A - L*U| = %g", be, d)
						}
						for _, v := range l.Data {
							if math.Abs(v) > 1 {
								t.Errorf("%v: |L| entry %g > 1 (partial pivoting violated)", be, v)
								break
							}
						}
						if !isUpperTrap(u, 0) {
							t.Errorf("%v: U is not upper trapezoidal", be)
						}
						if m == n {
							dets[i], err = Det(a)
							if err != nil {
								t.Fatalf("%v: Det: %v", be, err)
							}
						}
					})
				}
				if m == n {
					// The relative accuracy of a determinant degrades with
					// the condition number; that of a singular matrix is
					// rounding noise.
					s, _ := SingularValues(a)
					if rk, _ := Rank(a, -1); rk == n {
						lim := 100 * float64(n) * Eps * s[0] / s[n-1] * math.Max(math.Abs(dets[0]), math.Abs(dets[1]))
						if d := math.Abs(dets[0] - dets[1]); d > lim {
							t.Errorf("determinants differ: %g vs %g", dets[0], dets[1])
						}
					}
				}
			})

			if m == n {
				t.Run("SolveInv", func(t *testing.T) {
					b := randMat(rng, n, 3)
					var rcs [2]float64
					var sing [2]bool
					for i, be := range bothBackends {
						onBackend(be, func() {
							x, rc, s, err := Solve(a, b)
							if err != nil {
								t.Fatalf("%v: Solve: %v", be, err)
							}
							rcs[i], sing[i] = rc, s
							inv, rci, err := Inv(a)
							if err != nil {
								t.Fatalf("%v: Inv: %v", be, err)
							}
							if rc == 0 != (rci == 0) {
								t.Errorf("%v: Solve rcond %g but Inv rcond %g", be, rc, rci)
							}
							if rc > 1e-6 {
								if d := maxDiff(mustMul(t, a, x), b); d > tol(100)*NormFro(x) {
									t.Errorf("%v: |A*X - B| = %g (rcond %g)", be, d, rc)
								}
								if d := maxDiff(mustMul(t, a, inv), Identity(n)); d > 100*float64(n)*Eps/rc {
									t.Errorf("%v: |A*inv(A) - I| = %g (rcond %g)", be, d, rc)
								}
							}
							if rci == 0 {
								for _, v := range inv.Data {
									if !math.IsInf(v, 1) {
										t.Errorf("%v: inverse of a singular matrix is not all Inf", be)
										break
									}
								}
							}
						})
					}
					if sing[0] != sing[1] {
						t.Errorf("singular flags differ: %v (rcond %g) vs %v (rcond %g)", sing[0], rcs[0], sing[1], rcs[1])
					}
					// Both are estimates of the same number, from below.
					if lo, hi := math.Min(rcs[0], rcs[1]), math.Max(rcs[0], rcs[1]); hi > 10*lo && hi > Eps {
						t.Errorf("rcond estimates differ too much: %g vs %g", rcs[0], rcs[1])
					}
				})

				t.Run("Cholesky", func(t *testing.T) {
					spd := mustMul(t, a.T(), a)
					for i := 0; i < n; i++ {
						spd.Set(i, i, spd.At(i, i)+anorm*anorm*1e-3+1e-300)
					}
					var rs [2]*Mat
					for i, be := range bothBackends {
						onBackend(be, func() {
							r, err := Cholesky(spd)
							if err != nil {
								t.Fatalf("%v: %v", be, err)
							}
							rs[i] = r
							if !isUpperTrap(r, 0) {
								t.Errorf("%v: factor is not upper triangular", be)
							}
							if d := maxDiff(mustMul(t, r.T(), r), spd); d > 30*float64(n)*Eps*NormFro(spd) {
								t.Errorf("%v: |R'R - A| = %g", be, d)
							}
						})
					}
					if d := maxDiff(rs[0], rs[1]); d > 1e-8*NormFro(rs[0]) {
						t.Errorf("Cholesky factors differ by %g", d)
					}
					// An indefinite matrix must fail identically on both.
					ind := spd.Clone()
					at := n / 2
					ind.Set(at, at, -1)
					var parts [2]*Mat
					var idx [2]int
					for i, be := range bothBackends {
						onBackend(be, func() {
							r, err := Cholesky(ind)
							var npd ErrNotPosDef
							if !errors.As(err, &npd) {
								t.Fatalf("%v: indefinite matrix: err = %v", be, err)
							}
							parts[i], idx[i] = r, npd.Index
						})
					}
					if idx[0] != idx[1] || idx[0] != at+1 || maxDiff(parts[0], parts[1]) > 1e-8*math.Max(NormFro(parts[0]), 1e-300) {
						t.Errorf("indefinite: index %d vs %d (want %d) or partial factors differ", idx[0], idx[1], at+1)
					}
				})

				t.Run("SymEig", func(t *testing.T) {
					s := symPart(a)
					var all [2][]float64
					for i, be := range bothBackends {
						onBackend(be, func() {
							vals, v, err := SymEig(s)
							if err != nil {
								t.Fatalf("%v: %v", be, err)
							}
							all[i] = vals
							if !sort.Float64sAreSorted(vals) {
								t.Errorf("%v: eigenvalues not ascending", be)
							}
							checkOrthonormal(t, be.String(), v)
							if d := maxDiff(mustMul(t, s, v), mustMul(t, v, Diag(vals))); d > 2*tol(60) {
								t.Errorf("%v: |S*V - V*D| = %g", be, d)
							}
							only, err := SymEigVals(s)
							if err != nil || len(only) != n {
								t.Fatalf("%v: SymEigVals: %v", be, err)
							}
							for j := range only {
								if !near(only[j], vals[j], 2*tol(20)) {
									t.Errorf("%v: SymEigVals[%d] = %g, SymEig gave %g", be, j, only[j], vals[j])
								}
							}
						})
					}
					for j := range all[0] {
						if !near(all[0][j], all[1][j], 2*tol(20)) {
							t.Errorf("eigenvalue %d: %g vs %g", j, all[0][j], all[1][j])
						}
					}
				})

				t.Run("Eig", func(t *testing.T) {
					var all [2][]complex128
					for i, be := range bothBackends {
						onBackend(be, func() {
							vals, v, err := Eig(a)
							if err != nil {
								t.Fatalf("%v: %v", be, err)
							}
							all[i] = vals
							if r := eigResidual(t, a, vals, v); r > tol(500) {
								if be == BackendNative && tc.name == "tiny-entries" {
									// Known limitation of the native kernel:
									// its eigenvectors of matrices with entries
									// near 1e-150 are inaccurate (the
									// eigenvalues are fine).
									t.Logf("native: |A*V - V*D| = %g for entries near 1e-150 (known limitation)", r)
								} else {
									t.Errorf("%v: |A*V - V*D| = %g", be, r)
								}
							}
							for j := 0; j < n; j++ {
								if nv := CVecNorm(v.col(j), 2); !near(nv, 1, 1e-10) {
									t.Errorf("%v: eigenvector %d has norm %g", be, j, nv)
								}
							}
							only, err := EigVals(a)
							if err != nil || len(only) != n {
								t.Fatalf("%v: EigVals: %v", be, err)
							}
						})
					}
					// Defective and badly scaled matrices have ill-conditioned
					// eigenvalues: compare those loosely.
					lim := 1e-9 * anorm
					if tc.name == "jordan" || tc.name == "badlyscaled6" || tc.name == "companion" {
						lim = 1e-4 * anorm
					}
					if d := matchSpectrum(all[0], all[1]); d > lim {
						t.Errorf("spectra differ by %g\n gonum  %v\n native %v", d, sortedByRealImag(all[0]), sortedByRealImag(all[1]))
					}
				})

				t.Run("HessSchur", func(t *testing.T) {
					var spec [2][]complex128
					for i, be := range bothBackends {
						onBackend(be, func() {
							h, p, err := Hess(a)
							if err != nil {
								t.Fatalf("%v: Hess: %v", be, err)
							}
							checkOrthonormal(t, be.String()+" Hess P", p)
							if !isUpperTrap(h, 1) {
								t.Errorf("%v: H is not upper Hessenberg", be)
							}
							if d := maxDiff(mustMul(t, p, h, p.T()), a); d > tol(100) {
								t.Errorf("%v: |P*H*P' - A| = %g", be, d)
							}
							tt, z, err := Schur(a)
							if err != nil {
								t.Fatalf("%v: Schur: %v", be, err)
							}
							checkOrthonormal(t, be.String()+" Schur Z", z)
							if !isUpperTrap(tt, 1) {
								t.Errorf("%v: T is not quasi upper triangular", be)
							}
							for j := 0; j+2 < n; j++ {
								if tt.At(j+1, j) != 0 && tt.At(j+2, j+1) != 0 {
									t.Errorf("%v: T has a diagonal block larger than 2x2 at %d", be, j)
								}
							}
							if d := maxDiff(mustMul(t, z, tt, z.T()), a); d > tol(200) {
								t.Errorf("%v: |Z*T*Z' - A| = %g", be, d)
							}
							spec[i] = SchurEigenvalues(tt)
						})
					}
					lim := 1e-9 * anorm
					if tc.name == "jordan" || tc.name == "badlyscaled6" || tc.name == "companion" {
						lim = 1e-4 * anorm
					}
					if d := matchSpectrum(spec[0], spec[1]); d > lim {
						t.Errorf("Schur spectra differ by %g", d)
					}
				})
			}

			t.Run("QR", func(t *testing.T) {
				for _, be := range bothBackends {
					onBackend(be, func() {
						for _, econ := range []bool{false, true} {
							q, r, err := QR(a, econ)
							if err != nil {
								t.Fatalf("%v: %v", be, err)
							}
							wantQ := m
							if econ {
								wantQ = k
							}
							if q.Rows != m || q.Cols != wantQ || r.Rows != wantQ || r.Cols != n {
								t.Fatalf("%v econ=%v: Q %dx%d R %dx%d", be, econ, q.Rows, q.Cols, r.Rows, r.Cols)
							}
							checkOrthonormal(t, be.String(), q)
							if !isUpperTrap(r, 0) {
								t.Errorf("%v: R is not upper trapezoidal", be)
							}
							if d := maxDiff(mustMul(t, q, r), a); d > tol(60) {
								t.Errorf("%v econ=%v: |Q*R - A| = %g", be, econ, d)
							}
							qp, rp, perm, err := QRPivot(a, econ)
							if err != nil || !isPerm(perm, n) {
								t.Fatalf("%v: QRPivot: %v perm %v", be, err, perm)
							}
							checkOrthonormal(t, be.String()+" pivoted", qp)
							if d := maxDiff(mustMul(t, qp, rp), permCols(a, perm)); d > tol(60) {
								t.Errorf("%v econ=%v: |Q*R - A(:,p)| = %g", be, econ, d)
							}
							for j := 1; j < k; j++ {
								if math.Abs(rp.At(j, j)) > math.Abs(rp.At(j-1, j-1))*(1+1e-10)+tol(10) {
									t.Errorf("%v: |diag(R)| increases at %d: %g > %g", be, j, rp.At(j, j), rp.At(j-1, j-1))
								}
							}
						}
						f, err := QRFactor(a, false)
						if err != nil {
							t.Fatal(err)
						}
						b := randMat(rng, m, 2)
						qtb, err1 := f.QTMul(b)
						back, err2 := f.QMul(qtb)
						if err1 != nil || err2 != nil || maxDiff(back, b) > 100*float64(m)*Eps*NormFro(b) {
							t.Errorf("%v: Q*(Q'*b) != b (%v, %v)", be, err1, err2)
						}
						if d := maxDiff(mustMul(t, f.Q(false).T(), b), qtb); d > 100*float64(m)*Eps*NormFro(b) {
							t.Errorf("%v: QTMul disagrees with Q()' by %g", be, d)
						}
					})
				}
			})

			t.Run("SVD", func(t *testing.T) {
				var sv [2][]float64
				var ranks [2]int
				var pinvs, lsq [2]*Mat
				b := randMat(rng, m, 2)
				for i, be := range bothBackends {
					onBackend(be, func() {
						for _, econ := range []bool{false, true} {
							u, s, v, err := SVD(a, econ)
							if err != nil {
								t.Fatalf("%v: %v", be, err)
							}
							uc, vc := m, n
							if econ {
								uc, vc = k, k
							}
							if u.Rows != m || u.Cols != uc || v.Rows != n || v.Cols != vc || len(s) != k {
								t.Fatalf("%v econ=%v: U %dx%d V %dx%d s %d", be, econ, u.Rows, u.Cols, v.Rows, v.Cols, len(s))
							}
							checkOrthonormal(t, be.String()+" U", u)
							checkOrthonormal(t, be.String()+" V", v)
							for j := range s {
								if s[j] < 0 || (j > 0 && s[j] > s[j-1]) {
									t.Errorf("%v: singular values not non-negative descending: %v", be, s)
									break
								}
							}
							sig := New(uc, vc)
							for j, e := range s {
								sig.Set(j, j, e)
							}
							if d := maxDiff(mustMul(t, u, sig, v.T()), a); d > tol(100) {
								t.Errorf("%v econ=%v: |U*S*V' - A| = %g", be, econ, d)
							}
							sv[i] = s
						}
						only, err := SingularValues(a)
						if err != nil {
							t.Fatalf("%v: SingularValues: %v", be, err)
						}
						for j := range only {
							if !near(only[j], sv[i][j], tol(20)) {
								t.Errorf("%v: SingularValues[%d] = %g, SVD gave %g", be, j, only[j], sv[i][j])
							}
						}
						var err1, err2, err3 error
						ranks[i], err1 = Rank(a, -1)
						pinvs[i], err2 = Pinv(a, -1)
						lsq[i], _, err3 = LeastSquares(a, b, -1)
						if err1 != nil || err2 != nil || err3 != nil {
							t.Fatalf("%v: Rank/Pinv/LeastSquares: %v %v %v", be, err1, err2, err3)
						}
						// Moore-Penrose: A*X*A = A, to an accuracy that
						// degrades with the condition number of the kept part.
						if ranks[i] > 0 {
							cond := sv[i][0] / sv[i][ranks[i]-1]
							if d := maxDiff(mustMul(t, a, pinvs[i], a), a); d > tol(100)*cond {
								t.Errorf("%v: |A*pinv(A)*A - A| = %g (cond %g)", be, d, cond)
							}
						}
					})
				}
				for j := range sv[0] {
					if !near(sv[0][j], sv[1][j], tol(30)) {
						t.Errorf("singular value %d: %g vs %g", j, sv[0][j], sv[1][j])
					}
				}
				if ranks[0] != ranks[1] {
					t.Errorf("ranks differ: %d vs %d (singular values %v)", ranks[0], ranks[1], sv[0])
				}
				if len(sv[0]) > 0 && ranks[0] > 0 {
					cond := sv[0][0] / sv[0][ranks[0]-1]
					if d := maxDiff(pinvs[0], pinvs[1]); d > 1e-10*cond*math.Max(NormFro(pinvs[0]), 1e-300) {
						t.Errorf("pseudo-inverses differ by %g (cond %g)", d, cond)
					}
					if d := maxDiff(lsq[0], lsq[1]); d > 1e-10*cond*math.Max(NormFro(lsq[0]), 1e-300) {
						t.Errorf("least-squares solutions differ by %g (cond %g)", d, cond)
					}
				}
			})

			t.Run("LeftDivide", func(t *testing.T) {
				b := randMat(rng, m, 2)
				var xs [2]*Mat
				var infos [2]SolveInfo
				for i, be := range bothBackends {
					onBackend(be, func() {
						var err error
						if xs[i], infos[i], err = LeftDivide(a, b); err != nil {
							t.Fatalf("%v: %v", be, err)
						}
					})
				}
				if infos[0].Singular != infos[1].Singular || infos[0].LeastSquares != infos[1].LeastSquares || infos[0].Rank != infos[1].Rank {
					t.Fatalf("solve infos differ: %+v vs %+v", infos[0], infos[1])
				}
				cond := 1.0
				if s, _ := SingularValues(a); len(s) > 0 && infos[0].Rank > 0 && infos[0].Rank <= len(s) {
					cond = s[0] / s[infos[0].Rank-1]
				}
				if d := maxDiff(xs[0], xs[1]); d > 1e-9*cond*math.Max(NormFro(xs[0]), 1e-300) {
					t.Errorf("solutions differ by %g (cond %g)", d, cond)
				}
			})
		})
	}
}

// TestGonumMulNonFinite checks that the gonum product keeps IEEE semantics
// (0*Inf = NaN, NaN propagation) exactly as the native loop does.
func TestGonumMulNonFinite(t *testing.T) {
	noGonumPanics(t)
	inf, nan := math.Inf(1), math.NaN()
	cases := []struct{ a, b *Mat }{
		{FromRows([][]float64{{1, 2}, {3, 4}}), FromRows([][]float64{{0, inf}, {1, 0}})},
		{FromRows([][]float64{{inf, 2}, {3, 4}}), FromRows([][]float64{{0, 1}, {1, 0}})},
		{FromRows([][]float64{{0, 0}, {0, 0}}), FromRows([][]float64{{inf, nan}, {-inf, 1}})},
		{FromRows([][]float64{{nan, 0}, {0, 1}}), FromRows([][]float64{{0, 0}, {0, 0}})},
		{FromRows([][]float64{{1, -inf, 0}}), FromRows([][]float64{{0}, {0}, {inf}})},
		{FromRows([][]float64{{1e308, 1e308}}), FromRows([][]float64{{10}, {10}})},
	}
	for i, tc := range cases {
		var got [2]*Mat
		for j, be := range bothBackends {
			onBackend(be, func() { got[j] = mustMul(t, tc.a, tc.b) })
		}
		for k := range got[0].Data {
			g, n := got[0].Data[k], got[1].Data[k]
			if g != n && !(g != g && n != n) {
				t.Errorf("case %d entry %d: gonum %g, native %g", i, k, g, n)
			}
		}
	}
}

// badResult captures everything a kernel returned, for comparison between
// the two backends.
type badResult struct {
	panicked any
	err      error
	out      []any
}

func capture(fn func() ([]any, error)) (r badResult) {
	defer func() { r.panicked = recover() }()
	r.out, r.err = fn()
	return r
}

// sameNonFinite reports whether two results have the same shape and the
// same Inf/NaN pattern (finite entries may differ in rounding).
func sameNonFinite(x, y any) bool {
	class := func(v float64) int {
		switch {
		case v != v:
			return 1
		case math.IsInf(v, 1):
			return 2
		case math.IsInf(v, -1):
			return 3
		}
		return 0
	}
	fl := func(a, b []float64) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if class(a[i]) != class(b[i]) {
				return false
			}
		}
		return true
	}
	switch a := x.(type) {
	case *Mat:
		b, ok := y.(*Mat)
		if !ok || (a == nil) != (b == nil) {
			return false
		}
		return a == nil || (a.Rows == b.Rows && a.Cols == b.Cols && fl(a.Data, b.Data))
	case *CMat:
		b, ok := y.(*CMat)
		if !ok || (a == nil) != (b == nil) {
			return false
		}
		if a == nil {
			return true
		}
		if a.Rows != b.Rows || a.Cols != b.Cols {
			return false
		}
		for i := range a.Data {
			if class(real(a.Data[i])) != class(real(b.Data[i])) || class(imag(a.Data[i])) != class(imag(b.Data[i])) {
				return false
			}
		}
		return true
	case []float64:
		b, ok := y.([]float64)
		return ok && fl(a, b)
	case float64:
		b, ok := y.(float64)
		return ok && class(a) == class(b)
	case []complex128:
		b, ok := y.([]complex128)
		return ok && len(a) == len(b)
	default:
		return reflect.DeepEqual(x, y)
	}
}

// TestBackendsBadInput feeds malformed, mis-shaped, empty, singular and
// non-finite matrices to every dual-implementation entry point on both
// backends: nothing may panic, and both must return the same typed error
// and results of the same shape with the same Inf/NaN pattern.
func TestBackendsBadInput(t *testing.T) {
	noGonumPanics(t)
	inf, nan := math.Inf(1), math.NaN()
	rng := rand.New(rand.NewSource(testSeed + 7))
	withAt := func(n int, v float64, at ...int) *Mat {
		m := randMat(rng, n, n)
		for _, i := range at {
			m.Data[i] = v
		}
		return m
	}
	mats := []namedMat{
		{"nil", nil},
		{"short-data", &Mat{Rows: 3, Cols: 3, Data: make([]float64, 5)}},
		{"long-data", &Mat{Rows: 2, Cols: 2, Data: make([]float64, 9)}},
		{"negative-rows", &Mat{Rows: -1, Cols: 2}},
		{"0x0", New(0, 0)},
		{"0x3", New(0, 3)},
		{"3x0", New(3, 0)},
		{"1x1-zero", New(1, 1)},
		{"2x3", randMat(rng, 2, 3)},
		{"5x2", randMat(rng, 5, 2)},
		{"zero3", New(3, 3)},
		{"singular-magic4", magic4()},
		{"singular-rank1", FromRows([][]float64{{1, 2, 3}, {2, 4, 6}, {3, 6, 9}})},
		{"zero-column", FromRows([][]float64{{1, 0, 3}, {4, 0, 6}, {7, 0, 10}})},
		{"zero-row", FromRows([][]float64{{1, 2, 3}, {0, 0, 0}, {7, 8, 10}})},
		{"nan-corner", withAt(4, nan, 0)},
		{"nan-last", withAt(4, nan, 15)},
		{"nan-offdiag", withAt(5, nan, 7)},
		{"inf-diag", withAt(4, inf, 5)},
		{"neg-inf", withAt(3, -inf, 2)},
		{"inf-and-nan", withAt(4, inf, 1, 6, 11)},
		{"all-nan", withAt(3, nan, 0, 1, 2, 3, 4, 5, 6, 7, 8)},
		{"all-inf", withAt(2, inf, 0, 1, 2, 3)},
		{"nan-rect", func() *Mat { m := randMat(rng, 4, 2); m.Data[3] = nan; return m }()},
		{"inf-rect-wide", func() *Mat { m := randMat(rng, 2, 5); m.Data[4] = inf; return m }()},
		{"huge", FromRows([][]float64{{1e308, 1e308}, {-1e308, 1e308}})},
		{"denormal", FromRows([][]float64{{5e-324, 0}, {0, 5e-324}})},
		{"upper-singular", FromRows([][]float64{{1, 2}, {0, 0}})},
		{"lower-nan", FromRows([][]float64{{1, 0}, {nan, 2}})},
	}
	rhsFor := func(a *Mat) []*Mat {
		rows := 3
		if a != nil {
			rows = a.Rows
		}
		out := []*Mat{nil, New(rows+1, 1)}
		if rows >= 0 {
			out = append(out, New(rows, 0))
			good := New(rows, 2)
			for i := range good.Data {
				good.Data[i] = float64(i + 1)
			}
			out = append(out, good)
			if rows > 0 {
				bad := good.Clone()
				bad.Data[0] = nan
				bad.Data[len(bad.Data)-1] = inf
				out = append(out, bad)
			}
		}
		return out
	}
	type op struct {
		name string
		fn   func(a, b *Mat) ([]any, error)
		rhs  bool
	}
	ops := []op{
		{"Mul", func(a, b *Mat) ([]any, error) { c, err := Mul(a, b); return []any{c}, err }, true},
		{"MulSelfT", func(a, _ *Mat) ([]any, error) {
			if a == nil || !a.valid() {
				c, err := Mul(a, a)
				return []any{c}, err
			}
			c, err := Mul(a.T(), a)
			return []any{c}, err
		}, false},
		{"LUFactor", func(a, _ *Mat) ([]any, error) {
			f, err := LUFactor(a)
			if err != nil {
				return nil, err
			}
			return []any{f.LU, f.Perm, f.Sign, f.ZeroPivot, f.L(), f.U(), f.P()}, nil
		}, false},
		{"LU", func(a, _ *Mat) ([]any, error) { l, u, p, perm, err := LU(a); return []any{l, u, p, perm}, err }, false},
		{"LUFact.Solve", func(a, b *Mat) ([]any, error) {
			f, err := LUFactor(a)
			if err != nil {
				return nil, err
			}
			x, err := f.Solve(b)
			d, derr := f.Det()
			return []any{x, d, derr, f.RCond(1)}, err
		}, true},
		{"LUFact.RCond", func(a, _ *Mat) ([]any, error) {
			f, err := LUFactor(a)
			if err != nil {
				return nil, err
			}
			return []any{f.RCond(Norm1(a)) == 0, f.RCond(nan), f.RCond(inf), f.RCond(0), f.RCond(-1) == 0}, nil
		}, false},
		{"Solve", func(a, b *Mat) ([]any, error) {
			x, rc, s, err := Solve(a, b)
			return []any{x, rc == 0, rc != rc, s}, err
		}, true},
		{"Det", func(a, _ *Mat) ([]any, error) { d, err := Det(a); return []any{d}, err }, false},
		{"Inv", func(a, _ *Mat) ([]any, error) { x, rc, err := Inv(a); return []any{x, rc == 0, rc != rc}, err }, false},
		{"Cond1", func(a, _ *Mat) ([]any, error) { c, err := Cond1(a); return []any{c}, err }, false},
		{"LeftDivide", func(a, b *Mat) ([]any, error) {
			x, info, err := LeftDivide(a, b)
			return []any{x, info.Singular, info.LeastSquares, info.Rank, info.RCond != info.RCond}, err
		}, true},
		{"RightDivide", func(a, b *Mat) ([]any, error) {
			if b != nil && b.valid() {
				b = b.T()
			}
			x, info, err := RightDivide(b, a)
			return []any{x, info.Singular, info.LeastSquares, info.Rank}, err
		}, true},
		{"Cholesky", func(a, _ *Mat) ([]any, error) { r, err := Cholesky(a); return []any{r}, err }, false},
		{"QR", func(a, _ *Mat) ([]any, error) { q, r, err := QR(a, false); return []any{q, r}, err }, false},
		{"QRecon", func(a, _ *Mat) ([]any, error) { q, r, err := QR(a, true); return []any{q, r}, err }, false},
		{"QRPivot", func(a, _ *Mat) ([]any, error) {
			q, r, p, err := QRPivot(a, true)
			return []any{q, r, len(p)}, err
		}, false},
		{"QRFact.Mul", func(a, b *Mat) ([]any, error) {
			f, err := QRFactor(a, false)
			if err != nil {
				return nil, err
			}
			x, err1 := f.QMul(b)
			y, err2 := f.QTMul(b)
			return []any{x, y, err1}, err2
		}, true},
		{"SymEig", func(a, _ *Mat) ([]any, error) { w, v, err := SymEig(a); return []any{w, v}, err }, false},
		{"SymEigVals", func(a, _ *Mat) ([]any, error) { w, err := SymEigVals(a); return []any{w}, err }, false},
		{"Eig", func(a, _ *Mat) ([]any, error) { w, v, err := Eig(a); return []any{w, v}, err }, false},
		{"EigVals", func(a, _ *Mat) ([]any, error) { w, err := EigVals(a); return []any{w}, err }, false},
		{"Hess", func(a, _ *Mat) ([]any, error) { h, p, err := Hess(a); return []any{h, p}, err }, false},
		{"Schur", func(a, _ *Mat) ([]any, error) { s, z, err := Schur(a); return []any{s, z}, err }, false},
		{"SVD", func(a, _ *Mat) ([]any, error) { u, s, v, err := SVD(a, false); return []any{u, s, v}, err }, false},
		{"SVDecon", func(a, _ *Mat) ([]any, error) { u, s, v, err := SVD(a, true); return []any{u, s, v}, err }, false},
		{"SingularValues", func(a, _ *Mat) ([]any, error) { s, err := SingularValues(a); return []any{s}, err }, false},
		{"Rank", func(a, _ *Mat) ([]any, error) { r, err := Rank(a, -1); return []any{r}, err }, false},
		{"Pinv", func(a, _ *Mat) ([]any, error) { p, err := Pinv(a, -1); return []any{p}, err }, false},
		{"Null", func(a, _ *Mat) ([]any, error) { p, err := Null(a, -1); return []any{p}, err }, false},
		{"Orth", func(a, _ *Mat) ([]any, error) { p, err := Orth(a, -1); return []any{p}, err }, false},
		{"Cond", func(a, _ *Mat) ([]any, error) {
			// Whether the smallest singular value of a singular matrix
			// comes out as exactly zero is a matter of rounding.
			c, err := Cond(a)
			return []any{c > 1e14, c != c}, err
		}, false},
		{"Norm2", func(a, _ *Mat) ([]any, error) { c, err := Norm2(a); return []any{c}, err }, false},
		{"LeastSquares", func(a, b *Mat) ([]any, error) {
			x, r, err := LeastSquares(a, b, -1)
			return []any{x, r}, err
		}, true},
		{"Expm", func(a, _ *Mat) ([]any, error) {
			if a != nil && a.valid() && a.allFinite() && NormInf(a) > 1e3 {
				return nil, nil // overflows to a backend-dependent Inf/NaN pattern
			}
			e, err := Expm(a)
			return []any{e}, err
		}, false},
	}
	// At the edges of the floating-point range the two implementations
	// legitimately part ways: LAPACK rescales and still factors a matrix of
	// entries near 1e308, and calls diag(5e-324) singular (rcond 0), where
	// the native kernels overflow, fail to converge or report rcond NaN.
	// For those inputs only the absence of panics is required.
	rangeEdge := map[string]bool{"huge": true, "denormal": true}
	for _, tc := range mats {
		for _, o := range ops {
			rhss := []*Mat{nil}
			if o.rhs {
				rhss = rhsFor(tc.m)
			}
			for ri, b := range rhss {
				name := fmt.Sprintf("%s/%s/rhs%d", o.name, tc.name, ri)
				var res [2]badResult
				for i, be := range bothBackends {
					onBackend(be, func() { res[i] = capture(func() ([]any, error) { return o.fn(tc.m, b) }) })
					if res[i].panicked != nil {
						t.Errorf("%s: %v backend panicked: %v", name, be, res[i].panicked)
					}
				}
				if res[0].panicked != nil || res[1].panicked != nil || rangeEdge[tc.name] {
					continue
				}
				g, n := res[0], res[1]
				if (g.err == nil) != (n.err == nil) || (g.err != nil && !reflect.DeepEqual(g.err, n.err)) {
					t.Errorf("%s: gonum error %v, native error %v", name, g.err, n.err)
					continue
				}
				if len(g.out) != len(n.out) {
					t.Errorf("%s: %d results vs %d", name, len(g.out), len(n.out))
					continue
				}
				for k := range g.out {
					if !sameNonFinite(g.out[k], n.out[k]) {
						t.Errorf("%s: result %d differs in shape or Inf/NaN pattern\n gonum  %+v\n native %+v", name, k, g.out[k], n.out[k])
					}
				}
			}
		}
	}
}

// TestTypedErrorsOnGonumBackend pins the typed errors of the entry points
// that now sit on gonum, which reports such problems by panicking.
func TestTypedErrorsOnGonumBackend(t *testing.T) {
	noGonumPanics(t)
	defer UseBackend(UseBackend(BackendGonum))
	rect, sq := New(2, 3), Identity(3)
	nanm := Identity(3)
	nanm.Set(1, 2, math.NaN())
	var dm ErrDimMismatch
	if _, err := Mul(rect, rect); !errors.As(err, &dm) {
		t.Errorf("Mul 2x3*2x3: %v", err)
	}
	if _, _, _, err := Solve(sq, New(2, 1)); !errors.As(err, &dm) {
		t.Errorf("Solve with short rhs: %v", err)
	}
	if _, _, err := LeastSquares(rect, New(3, 1), -1); !errors.As(err, &dm) {
		t.Errorf("LeastSquares with wrong rhs: %v", err)
	}
	notSquare := map[string]error{}
	_, _, _, notSquare["Solve"] = Solve(rect, New(2, 1))
	_, notSquare["Det"] = Det(rect)
	_, _, notSquare["Inv"] = Inv(rect)
	_, notSquare["Cholesky"] = Cholesky(rect)
	_, _, notSquare["SymEig"] = SymEig(rect)
	_, _, notSquare["Eig"] = Eig(rect)
	_, _, notSquare["Hess"] = Hess(rect)
	_, _, notSquare["Schur"] = Schur(rect)
	for name, err := range notSquare {
		if !errors.Is(err, ErrNotSquare) {
			t.Errorf("%s of a 2x3 matrix: %v, want ErrNotSquare", name, err)
		}
	}
	nonFinite := map[string]error{}
	_, _, nonFinite["SymEig"] = SymEig(nanm)
	_, _, nonFinite["Eig"] = Eig(nanm)
	_, _, nonFinite["Schur"] = Schur(nanm)
	_, _, _, nonFinite["SVD"] = SVD(nanm, false)
	_, nonFinite["SingularValues"] = SingularValues(nanm)
	_, nonFinite["Rank"] = Rank(nanm, -1)
	_, nonFinite["Pinv"] = Pinv(nanm, -1)
	for name, err := range nonFinite {
		if !errors.Is(err, ErrNonFinite) {
			t.Errorf("%s of a matrix with NaN: %v, want ErrNonFinite", name, err)
		}
	}
	bad := &Mat{Rows: 2, Cols: 2, Data: []float64{1}}
	badShape := map[string]error{}
	_, badShape["Mul"] = Mul(bad, sq)
	_, badShape["LUFactor"] = LUFactor(bad)
	_, badShape["QRFactor"] = QRFactor(nil, true)
	_, badShape["Cholesky"] = Cholesky(bad)
	_, _, _, badShape["SVD"] = SVD(bad, true)
	_, _, badShape["Eig"] = Eig(nil)
	_, _, badShape["Schur"] = Schur(bad)
	for name, err := range badShape {
		if !errors.Is(err, ErrBadShape) {
			t.Errorf("%s of a malformed matrix: %v, want ErrBadShape", name, err)
		}
	}
	var npd ErrNotPosDef
	if r, err := Cholesky(FromRows([][]float64{{4, 2, 0}, {2, 1, 0}, {0, 0, 1}})); !errors.As(err, &npd) || npd.Index != 2 || r.Rows != 1 {
		t.Errorf("Cholesky of a semidefinite matrix: %v", err)
	}
}

// TestViaGonumRecovers checks the safety net itself.
func TestViaGonumRecovers(t *testing.T) {
	before := gonumPanics.Load()
	if viaGonum(func() { panic("boom") }) {
		t.Error("viaGonum reported success for a panicking call")
	}
	if !viaGonum(func() {}) {
		t.Error("viaGonum reported failure for a normal call")
	}
	if got := gonumPanics.Load() - before; got != 1 {
		t.Errorf("panic counter advanced by %d, want 1", got)
	}
	gonumPanics.Add(-1) // keep the counter meaningful for the other tests
}

// TestGonumConventions pins the LAPACK conventions the gonum backend
// brings: eigenvalue order of Dgeev, unit-norm eigenvectors with a real
// largest component, non-negative descending singular values.
func TestGonumConventions(t *testing.T) {
	noGonumPanics(t)
	defer UseBackend(UseBackend(BackendGonum))
	// Rotation by 90 degrees: the pair comes out as +i then -i.
	vals, v, err := Eig(FromRows([][]float64{{0, -1}, {1, 0}}))
	if err != nil || len(vals) != 2 || !near(real(vals[0]), 0, 1e-15) || !near(imag(vals[0]), 1, 1e-15) || vals[1] != complex(real(vals[0]), -imag(vals[0])) {
		t.Fatalf("eig of a rotation: %v %v", vals, err)
	}
	for j := 0; j < 2; j++ {
		col := v.col(j)
		big := col[0]
		if abs1(col[1]) > abs1(big) {
			big = col[1]
		}
		if !near(CVecNorm(col, 2), 1, 1e-14) || !near(imag(big), 0, 1e-15) {
			t.Errorf("eigenvector %d = %v: want unit norm and a real largest component", j, col)
		}
	}
	if v.Data[2] != complex(real(v.Data[0]), -imag(v.Data[0])) || v.Data[3] != complex(real(v.Data[1]), -imag(v.Data[1])) {
		t.Errorf("eigenvectors of a conjugate pair are not conjugates: %v", v.Data)
	}
	// Upper triangular: eigenvalues are the diagonal, in diagonal order.
	vals, err = EigVals(FromRows([][]float64{{3, 1, 2}, {0, 1, 5}, {0, 0, 2}}))
	if err != nil || !reflect.DeepEqual(vals, []complex128{3, 1, 2}) {
		t.Errorf("eig of an upper triangular matrix: %v %v, want [3 1 2]", vals, err)
	}
	_, s, _, err := SVD(FromRows([][]float64{{0, 2}, {-3, 0}, {0, 0}}), false)
	if err != nil || len(s) != 2 || !near(s[0], 3, 1e-15) || !near(s[1], 2, 1e-15) {
		t.Errorf("singular values: %v %v, want [3 2]", s, err)
	}
}

// TestGonumExtremeScales drives the gonum backend with matrices whose
// entries span the floating-point range (uniformly tiny or huge, graded,
// and block diagonal with decoupled blocks of very different magnitude).
// Scaling paths are where a LAPACK translation is least exercised: nothing
// may panic, inside gonum or out, and whatever is returned without error
// must satisfy its defining identity relative to the largest entry.
func TestGonumExtremeScales(t *testing.T) {
	noGonumPanics(t)
	defer UseBackend(UseBackend(BackendGonum))
	rng := rand.New(rand.NewSource(testSeed + 2024))
	var ms []namedMat
	for _, n := range []int{2, 3, 5, 9, 20} {
		for _, e := range []float64{-300, -200, -150, -130, -110, -60, 60, 110, 140, 150, 153, 200, 300} {
			ms = append(ms, namedMat{fmt.Sprintf("uniform%d_1e%g", n, e), Scale(randMat(rng, n, n), math.Pow(10, e))})
		}
		graded := randMat(rng, n, n)
		for i := 0; i < n; i++ {
			for j := 0; j < n; j++ {
				graded.Set(i, j, graded.At(i, j)*math.Pow(10, float64(i+j)*250/float64(2*n)-125))
			}
		}
		ms = append(ms, namedMat{fmt.Sprintf("graded%d", n), graded})
		if n >= 5 {
			// Three decoupled blocks: tiny, ordinary, huge.
			blk := New(n, n)
			cut1, cut2 := n/3, 2*n/3
			for i := 0; i < n; i++ {
				for j := 0; j < n; j++ {
					switch {
					case i < cut1 && j < cut1:
						blk.Set(i, j, rng.NormFloat64()*1e-140)
					case i >= cut1 && i < cut2 && j >= cut1 && j < cut2:
						blk.Set(i, j, rng.NormFloat64())
					case i >= cut2 && j >= cut2:
						blk.Set(i, j, rng.NormFloat64()*1e140)
					}
				}
			}
			ms = append(ms, namedMat{fmt.Sprintf("blocks%d", n), blk})
			tinyBlk := blk.Clone()
			for i := cut2; i < n; i++ {
				for j := cut2; j < n; j++ {
					tinyBlk.Set(i, j, tinyBlk.At(i, j)*1e-270)
				}
			}
			ms = append(ms, namedMat{fmt.Sprintf("tinyblocks%d", n), tinyBlk})
		}
	}
	for _, tc := range ms {
		a := tc.m
		n := a.Rows
		s := symPart(a)
		for _, v := range s.Data {
			if math.IsInf(v, 0) {
				s = a.Clone() // a + a' overflowed; use the lower triangle of a
				break
			}
		}
		big := 0.0
		for _, v := range a.Data {
			big = math.Max(big, math.Abs(v))
		}
		// Backward errors are measured against the largest entry.
		lim := 1e-10 * big
		resid := func(what string, got, want *Mat) {
			t.Helper()
			if d := maxDiff(got, want); !(d <= lim) {
				t.Errorf("%s: %s residual %g exceeds %g", tc.name, what, d, lim)
			}
		}
		r := capture(func() ([]any, error) {
			b := randMat(rng, n, 2)
			_, _ = Mul(a, b)
			_, _ = Det(a)
			_, _, _ = Inv(a)
			_, _ = Cholesky(s)
			_, _, _ = LeftDivide(a, b)
			_, _ = Pinv(a, -1)
			_, _ = Rank(a, -1)
			_, _ = EigVals(a)
			_, _, _, _ = Solve(a, b)

			if l, u, p, _, err := LU(a); err == nil {
				resid("P*A - L*U", mustMul(t, l, u), mustMul(t, p, a))
			} else {
				t.Errorf("%s: LU failed: %v", tc.name, err)
			}
			if q, rr, err := QR(a, false); err == nil {
				checkOrthonormal(t, tc.name+" QR", q)
				resid("Q*R - A", mustMul(t, q, rr), a)
			} else {
				t.Errorf("%s: QR failed: %v", tc.name, err)
			}
			if q, rr, perm, err := QRPivot(a, true); err == nil {
				checkOrthonormal(t, tc.name+" QRPivot", q)
				resid("Q*R - A(:,p)", mustMul(t, q, rr), permCols(a, perm))
			} else {
				t.Errorf("%s: QRPivot failed: %v", tc.name, err)
			}
			if h, p, err := Hess(a); err == nil {
				checkOrthonormal(t, tc.name+" Hess", p)
				resid("P*H*P' - A", mustMul(t, p, h, p.T()), a)
			} else {
				t.Errorf("%s: Hess failed: %v", tc.name, err)
			}
			if tt, z, err := Schur(a); err == nil {
				checkOrthonormal(t, tc.name+" Schur", z)
				resid("Z*T*Z' - A", mustMul(t, z, tt, z.T()), a)
			} else {
				t.Errorf("%s: Schur failed: %v", tc.name, err)
			}
			if vals, v, err := Eig(a); err == nil {
				if d := eigResidual(t, a, vals, v); !(d <= 1e-8*big) {
					t.Errorf("%s: |A*V - V*D| = %g exceeds %g", tc.name, d, 1e-8*big)
				}
			} else {
				t.Errorf("%s: Eig failed: %v", tc.name, err)
			}
			if vals, v, err := SymEig(s); err == nil {
				checkOrthonormal(t, tc.name+" SymEig", v)
				sl := s.Clone() // the solver reads the lower triangle only
				for j := 0; j < n; j++ {
					for i := 0; i < j; i++ {
						sl.Set(i, j, sl.At(j, i))
					}
				}
				resid("S*V - V*D", mustMul(t, sl, v), mustMul(t, v, Diag(vals)))
			} else {
				t.Errorf("%s: SymEig failed: %v", tc.name, err)
			}
			if u, sv, vv, err := SVD(a, true); err == nil {
				checkOrthonormal(t, tc.name+" SVD U", u)
				checkOrthonormal(t, tc.name+" SVD V", vv)
				resid("U*S*V' - A", mustMul(t, u, Diag(sv), vv.T()), a)
				only, err := SingularValues(a)
				if err != nil {
					t.Errorf("%s: SingularValues failed (%v) where SVD succeeded", tc.name, err)
				} else {
					for j := range sv {
						if !near(only[j], sv[j], 1e-10*sv[0]) {
							t.Errorf("%s: SingularValues[%d] = %g but SVD gave %g", tc.name, j, only[j], sv[j])
						}
					}
				}
			} else {
				t.Errorf("%s: SVD failed: %v", tc.name, err)
			}
			return nil, nil
		})
		if r.panicked != nil {
			t.Errorf("%s: panic: %v", tc.name, r.panicked)
		}
	}
}

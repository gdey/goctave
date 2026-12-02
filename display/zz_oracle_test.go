package display

import "testing"

// TestOracleFiles runs last (this file sorts after the table tests that
// register the oracle cases).
func TestOracleFiles(t *testing.T) {
	if len(ranTables) != oracleTables {
		t.Skip("table tests did not run")
	}
	checkOracleTruth(t)
	checkOracleFiles(t)
}

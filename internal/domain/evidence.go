package domain

// EvidenceTypes are the kinds of proof a criterion can require and a skill can produce.
var EvidenceTypes = []string{"unit-test", "integration-test", "e2e", "browser", "static-analysis", "build", "inspection", "document"}

// ValidEvidenceType reports whether s is a known evidence type.
func ValidEvidenceType(s string) bool { return containsString(EvidenceTypes, s) }

// ValidMode reports whether s is an execution mode (FAST, STANDARD, DEEP).
func ValidMode(s string) bool { return modes[s] }

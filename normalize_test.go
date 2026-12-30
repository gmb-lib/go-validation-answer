package answer

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"
)

// testIDCodeLV returns a Latvian personal identity code in the PNO form the
// validation provider reports: the country, a six-digit leading group (not a date
// of birth, in the modern Latvian form) and a five-digit serial. Each test person
// is one repeated digit, so a reader can see at a glance that it is a placeholder
// and which signer it belongs to.
//
// It is assembled from those parts at run time rather than written as a literal —
// an identifier-shaped constant in the source is indistinguishable from a
// credential to a secret scanner, and indistinguishable from a real person's code
// to a reader.
func testIDCodeLV(digit int) string {
	d := strconv.Itoa(digit)

	return "PNOLV-" + strings.Repeat(d, 6) + "-" + strings.Repeat(d, 5)
}

// testRegNoLV returns a Latvian organisation registration number in the NTR form
// the validation provider reports: the country and an eleven-digit number whose
// leading group identifies the register. Assembled from its parts for the same
// reason as testIDCodeLV, and with the same visible-placeholder rule — the serial
// is a run of one digit, so nobody reads it as a real company.
func testRegNoLV(digit int) string {
	return "NTRLV-" + testRegDigitsLV(digit)
}

// testRegDigitsLV is the bare number, without the NTR prefix — the provider
// reports it in both forms, and the bare one is the shape a prefix-matching
// search cannot see.
func testRegDigitsLV(digit int) string {
	const register = "4000"

	return register + strings.Repeat(strconv.Itoa(digit), 7)
}

// The two test people the fixtures below sign as, and the organisation.
var (
	firstSignerID  = testIDCodeLV(1)
	secondSignerID = testIDCodeLV(2)
	testOrgRegNo   = testRegDigitsLV(0)
)

// passingReport is a signerExt-layout report (nested identity, flat times,
// string file list): one qualified personal signature on a container.
var passingReport = `{"data":{"signatureForm":"ASiC-E","validationLevel":"LTA",` +
	`"signaturesExt":[{"id":"S1","indication":"TOTAL-PASSED","signatureLevel":"QESIG",` +
	`"signatureFormat":"XAdES_BASELINE_LT",` +
	`"signerExt":{"signedby":"TEST SIGNER","signerSerialNumber":"` + firstSignerID + `"},` +
	`"timeStamp":"2026-06-27T07:22:26Z","ocspResponceTime":"2026-06-27T07:22:27Z",` +
	`"maximumValidityTime":"2030-01-01T00:00:00Z","errors":[],"warnings":[]}],` +
	`"signaturesCount":1,"validSignaturesCount":1,` +
	`"validatedDocument":{"fileName":"c.asice","includedFiles":["contract.pdf"]}}}`

// archivalReport is the OTHER layout (top-level identity, times nested under
// info, data-level object file list): a re-validated archive-timestamped
// container, as the validation API family also produces. Mirrors a real
// post-archive report byte-shape with a synthesized signer.
var archivalReport = `{"data":{"includedFiles":[{"filename":"test.txt"}],` +
	`"signatureForm":"ASiC-E","signaturesCount":1,` +
	`"signaturesExt":[{"errors":[],"id":"id-1","indication":"TOTAL-PASSED",` +
	`"info":{"bestSignatureTime":"2026-07-19T08:57:32Z","ocspResponseCreationTime":"2026-07-19T08:57:33Z",` +
	`"signatureProductionPlace":{},"signerRole":[],"timestampCreationTime":"2026-07-19T08:57:32Z"},` +
	`"signatureFormat":"XAdES_BASELINE_LTA","signatureLevel":"QESIG",` +
	`"signedBy":"TEST SIGNER","signerSerialNumber":"` + firstSignerID + `","subIndication":"",` +
	`"warnings":[{"content":"The trusted list is not considered as fresh!"}]}],` +
	`"validSignaturesCount":1,"validatedDocument":{"filename":"1.extended.edoc"},` +
	`"validationLevel":"ARCHIVAL_DATA"}}`

func TestNormalizePassedQualifiedPerson(t *testing.T) {
	res, err := NormalizeReport([]byte(passingReport))
	if err != nil {
		t.Fatalf("NormalizeReport: %v", err)
	}
	if res.Verdict != VerdictPassed || !res.Pass {
		t.Fatalf("verdict: got %q pass=%v", res.Verdict, res.Pass)
	}
	if res.Format != "XAdES_BASELINE_LT" || res.Level != "QESIG" {
		t.Fatalf("format/level: got %q/%q", res.Format, res.Level)
	}
	if res.Signer != "TEST SIGNER" || res.SignerSerial != firstSignerID || res.Organization != "" {
		t.Fatalf("identity: got %q/%q/%q", res.Signer, res.SignerSerial, res.Organization)
	}
	if res.ContainerForm != "ASiC-E" {
		t.Fatalf("containerForm: got %q", res.ContainerForm)
	}
	if res.SigningTime != "2026-06-27T07:22:26Z" || res.RevocationTime != "2026-06-27T07:22:27Z" ||
		res.MaxValidityTime != "2030-01-01T00:00:00Z" {
		t.Fatalf("times: got %q/%q/%q", res.SigningTime, res.RevocationTime, res.MaxValidityTime)
	}
	if len(res.SignedFiles) != 1 || res.SignedFiles[0] != "contract.pdf" {
		t.Fatalf("signedFiles: got %v", res.SignedFiles)
	}
	if res.Warnings == nil || len(res.Warnings) != 0 || res.Errors == nil || len(res.Errors) != 0 {
		t.Fatalf("notes: got %v / %v (want empty non-nil)", res.Warnings, res.Errors)
	}
	if len(res.Signatures) != 1 || res.Signatures[0].Signer != "TEST SIGNER" {
		t.Fatalf("signatures: got %v", res.Signatures)
	}
}

// The archival layout resolves the same facts from its different placements:
// identity from the entry's top level, signing time from info.bestSignatureTime,
// revocation time from info.ocspResponseCreationTime, files from the data-level
// object list — and the validation level is captured.
func TestNormalizeArchivalLayout(t *testing.T) {
	res, err := NormalizeReport([]byte(archivalReport))
	if err != nil {
		t.Fatalf("NormalizeReport: %v", err)
	}
	if res.Verdict != VerdictPassed || !res.Pass {
		t.Fatalf("verdict: got %q pass=%v", res.Verdict, res.Pass)
	}
	if res.Format != "XAdES_BASELINE_LTA" || res.Level != "QESIG" {
		t.Fatalf("format/level: got %q/%q", res.Format, res.Level)
	}
	if res.Signer != "TEST SIGNER" || res.SignerSerial != firstSignerID {
		t.Fatalf("identity from the top-level layout: got %q/%q", res.Signer, res.SignerSerial)
	}
	if res.SigningTime != "2026-07-19T08:57:32Z" {
		t.Fatalf("signingTime from info.bestSignatureTime: got %q", res.SigningTime)
	}
	if res.RevocationTime != "2026-07-19T08:57:33Z" {
		t.Fatalf("revocationTime from info.ocspResponseCreationTime: got %q", res.RevocationTime)
	}
	if len(res.SignedFiles) != 1 || res.SignedFiles[0] != "test.txt" {
		t.Fatalf("signedFiles from the data-level object list: got %v", res.SignedFiles)
	}
	if len(res.Warnings) != 1 {
		t.Fatalf("warnings: got %v", res.Warnings)
	}
	if res.ValidationLevel != "ARCHIVAL_DATA" {
		t.Fatalf("validationLevel: got %q", res.ValidationLevel)
	}
}

// The signerExt layout also serves archive-timestamped documents: the LTA
// format, the archival validation level, and a populated maximum-validity
// horizon all normalize from the same fields. Mirrors a real post-archive
// report byte-shape with a synthesized signer.
func TestNormalizeArchivedSignerExtLayout(t *testing.T) {
	v2Archival := `{"data":{"signatureForm":"ASiC-E","signaturesCount":1,` +
		`"signaturesExt":[{"errors":[],"id":"id-1","indication":"TOTAL-PASSED",` +
		`"ocspResponceTime":"2026-07-19T08:57:33Z","signatureFormat":"XAdES_BASELINE_LTA",` +
		`"signatureLevel":"QESIG",` +
		`"signerExt":{"signatureProductionPlace":{},"signedby":"TEST SIGNER","signerRole":[],` +
		`"signerSerialNumber":"` + firstSignerID + `"},"subIndication":"",` +
		`"timeStamp":"2026-07-19T08:57:32Z",` +
		`"warnings":[{"content":"The trusted list is not considered as fresh!"}],` +
		`"maximumValidityTime":"2027-12-13T08:36:59Z"}],"validSignaturesCount":1,` +
		`"validatedDocument":{"fileName":"1.extended.edoc","includedFiles":["test.txt"]},` +
		`"validationLevel":"ARCHIVAL_DATA"}}`

	res, err := NormalizeReport([]byte(v2Archival))
	if err != nil {
		t.Fatalf("NormalizeReport: %v", err)
	}
	if res.Verdict != VerdictPassed || res.Format != "XAdES_BASELINE_LTA" || res.Level != "QESIG" {
		t.Fatalf("got %q/%q/%q", res.Verdict, res.Format, res.Level)
	}
	if res.MaxValidityTime != "2027-12-13T08:36:59Z" {
		t.Fatalf("maxValidityTime: got %q", res.MaxValidityTime)
	}
	if res.ValidationLevel != "ARCHIVAL_DATA" {
		t.Fatalf("validationLevel: got %q", res.ValidationLevel)
	}
	if len(res.SignedFiles) != 1 || res.SignedFiles[0] != "test.txt" {
		t.Fatalf("signedFiles: got %v", res.SignedFiles)
	}
	if len(res.Warnings) != 1 {
		t.Fatalf("warnings: got %v", res.Warnings)
	}
}

func TestNormalizeMultipleSignatures(t *testing.T) {
	twoSigs := `{"data":{"signatureForm":"ASiC-E",` +
		`"signaturesExt":[` +
		`{"id":"S1","indication":"TOTAL-PASSED","signatureLevel":"QESIG","signatureFormat":"XAdES_BASELINE_LT",` +
		`"signerExt":{"signedby":"FIRST SIGNER","signerSerialNumber":"` + firstSignerID + `"},` +
		`"timeStamp":"2026-06-28T10:00:00Z","ocspResponceTime":"2026-06-28T10:00:01Z","errors":[],"warnings":[]},` +
		`{"id":"S2","indication":"TOTAL-PASSED","signatureLevel":"QESIG","signatureFormat":"XAdES_BASELINE_LT",` +
		`"signerExt":{"signedby":"SECOND SIGNER","signerSerialNumber":"` + secondSignerID + `"},` +
		`"timeStamp":"2026-06-28T11:00:00Z","ocspResponceTime":"2026-06-28T11:00:01Z","errors":[],"warnings":[]}],` +
		`"signaturesCount":2,"validSignaturesCount":2,` +
		`"validatedDocument":{"fileName":"c.asice","includedFiles":["contract.pdf"]}}}`

	res, err := NormalizeReport([]byte(twoSigs))
	if err != nil {
		t.Fatalf("NormalizeReport: %v", err)
	}
	if res.Verdict != VerdictPassed || len(res.Signatures) != 2 {
		t.Fatalf("got %q / %d signatures", res.Verdict, len(res.Signatures))
	}
	if res.Signatures[0].Signer != "FIRST SIGNER" || res.Signatures[1].Signer != "SECOND SIGNER" {
		t.Fatalf("signers: got %q, %q", res.Signatures[0].Signer, res.Signatures[1].Signer)
	}
	if res.Signatures[1].SigningTime != "2026-06-28T11:00:00Z" {
		t.Fatalf("second signingTime: got %q", res.Signatures[1].SigningTime)
	}
	// The top-level per-signer fields mirror the first signature (backward compat).
	if res.Signer != "FIRST SIGNER" || res.SignerSerial != firstSignerID {
		t.Fatalf("top-level mirror: got signer=%q serial=%q", res.Signer, res.SignerSerial)
	}
}

func TestNormalizeOrgSealWithWarnings(t *testing.T) {
	orgSeal := `{"data":{"signatureForm":"PDF",` +
		`"signaturesExt":[{"id":"S1","indication":"TOTAL-PASSED","signatureLevel":"ADESEAL_QC",` +
		`"signatureFormat":"PAdES_BASELINE_LT",` +
		`"signerExt":{"signedby":"EXAMPLE ORG SEAL","organization":"Example Org",` +
		`"signerSerialNumber":"` + testOrgRegNo + `","registrationNumber":"NTRLV-` + testOrgRegNo + `"},` +
		`"timeStamp":"2026-06-27T07:22:26Z","ocspResponceTime":"2026-06-27T07:22:26Z",` +
		`"errors":[],"warnings":[{"content":"The private key does not reside in a QSCD at (best) signing time!"},` +
		`{"content":"The private key does not reside in a QSCD at issuance time!"}]}],` +
		`"signaturesCount":1,"validSignaturesCount":1,` +
		`"validatedDocument":{"fileName":"a.signed.pdf","includedFiles":["Partial PDF"]}}}`

	res, err := NormalizeReport([]byte(orgSeal))
	if err != nil {
		t.Fatalf("NormalizeReport: %v", err)
	}
	if res.Verdict != VerdictPassed || !res.Pass {
		t.Fatalf("verdict: got %q pass=%v (warnings must not fail the verdict)", res.Verdict, res.Pass)
	}
	if res.Level != "ADESEAL_QC" || res.Signatures[0].Level != "ADESEAL_QC" {
		t.Fatalf("level: got %q/%q (want the provider's code, at the top and on the signature)", res.Level, res.Signatures[0].Level)
	}
	if res.SignerSerial != testRegNoLV(0) || res.Organization != "Example Org" {
		t.Fatalf("org identity: got %q/%q (registration number preferred)", res.SignerSerial, res.Organization)
	}
	if len(res.Warnings) != 2 {
		t.Fatalf("warnings: got %v (want 2)", res.Warnings)
	}
	// A single PDF reports a placeholder, not real file names — the list stays empty.
	if len(res.SignedFiles) != 0 {
		t.Fatalf("signedFiles: got %v (want empty for a PDF)", res.SignedFiles)
	}
	if res.MaxValidityTime != "" {
		t.Fatalf("maxValidityTime: got %q (want empty when absent)", res.MaxValidityTime)
	}
}

func TestNormalizeFailedAndIndeterminate(t *testing.T) {
	failed := `{"data":{"signaturesExt":[{"indication":"TOTAL-FAILED","signatureLevel":"QESIG",` +
		`"signerExt":{"signedby":"X"}}],"signaturesCount":1,"validSignaturesCount":0}}`
	res, err := NormalizeReport([]byte(failed))
	if err != nil {
		t.Fatalf("NormalizeReport: %v", err)
	}
	if res.Verdict != VerdictFailed || res.Pass {
		t.Fatalf("expected FAILED/!pass, got %q pass=%v", res.Verdict, res.Pass)
	}

	// All-passed indications but a count mismatch is INDETERMINATE, not PASSED.
	mismatch := `{"data":{"signaturesExt":[{"indication":"TOTAL-PASSED","signatureLevel":"QESIG"}],` +
		`"signaturesCount":2,"validSignaturesCount":1}}`
	if res, err = NormalizeReport([]byte(mismatch)); err != nil || res.Verdict != VerdictIndeterminate || res.Pass {
		t.Fatalf("expected INDETERMINATE/!pass, got %+v err=%v", res, err)
	}

	// No signatures → INDETERMINATE.
	empty := `{"data":{"signaturesExt":[],"signaturesCount":0,"validSignaturesCount":0}}`
	if res, err = NormalizeReport([]byte(empty)); err != nil || res.Verdict != VerdictIndeterminate {
		t.Fatalf("expected INDETERMINATE for no signatures, got %+v err=%v", res, err)
	}

	// Not JSON at all → error, never a fabricated verdict.
	if _, err := NormalizeReport([]byte("not json")); err == nil {
		t.Fatal("expected an error for unparseable input")
	}
}

// reportWith builds a report that lists one signature per indication and states
// the two counts independently of that list.
func reportWith(count, valid int, indications ...string) []byte {
	entries := make([]string, 0, len(indications))
	for _, ind := range indications {
		entries = append(entries, `{"indication":"`+ind+`"}`)
	}

	return []byte(`{"data":{"signaturesExt":[` + strings.Join(entries, ",") + `],` +
		`"signaturesCount":` + strconv.Itoa(count) + `,"validSignaturesCount":` + strconv.Itoa(valid) + `}}`)
}

// A report passes only when the number of signatures it lists equals both of its
// own counts: otherwise a signature it counts is missing from the answer, or the
// answer shows one the report does not count. A failed signature that is listed
// fails the document whatever the counts say.
func TestOverallVerdictAccountsForEveryCountedSignature(t *testing.T) {
	const (
		passed = "TOTAL-PASSED"
		failed = "TOTAL-FAILED"
	)

	cases := []struct {
		name   string
		report []byte
		want   string
	}{
		{"counts two, lists one", reportWith(2, 2, passed), VerdictIndeterminate},
		{"counts one, lists two", reportWith(1, 1, passed, passed), VerdictIndeterminate},
		{"counts two, lists three", reportWith(2, 2, passed, passed, passed), VerdictIndeterminate},
		{"only the total differs", reportWith(3, 2, passed, passed), VerdictIndeterminate},
		{"only the valid count differs", reportWith(2, 1, passed, passed), VerdictIndeterminate},
		{"counts two, lists one failed", reportWith(2, 2, failed), VerdictFailed},
		{"counts one, lists two, one failed", reportWith(1, 1, passed, failed), VerdictFailed},
		{"one signature, counted", reportWith(1, 1, passed), VerdictPassed},
		{"three signatures, counted", reportWith(3, 3, passed, passed, passed), VerdictPassed},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, err := NormalizeReport(tc.report)
			if err != nil {
				t.Fatalf("NormalizeReport: %v", err)
			}
			if res.Verdict != tc.want || res.Pass != (tc.want == VerdictPassed) {
				t.Fatalf("got %q pass=%v, want %q", res.Verdict, res.Pass, tc.want)
			}
		})
	}
}

// The level is the provider's code unchanged, on each signature and at the top:
// no code is mapped, merged or guessed, and it is what goes on the wire.
func TestLevelIsTheProvidersCode(t *testing.T) {
	codes := []string{"QESIG", "QESEAL", "QES", "QES_EDL", "ADESIG_QC", "ADESEAL_QC", "ADES_QC",
		"ADESIG", "ADESEAL", "ADES", "INDETERMINATE_QESIG", "NOT_ADES_QC_QSCD", "NA", "SOMETHING"}
	for _, code := range codes {
		res, err := NormalizeReport([]byte(`{"data":{"signaturesExt":[{"signatureLevel":"` + code + `"}]}}`))
		if err != nil {
			t.Fatalf("NormalizeReport: %v", err)
		}
		raw, err := json.Marshal(res)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		if n := strings.Count(string(raw), `"level":"`+code+`"`); n != 2 {
			t.Errorf("code %q: %d of 2 levels carry it: %s", code, n, raw)
		}
	}
}

// The wire contract: a fully-populated answer marshals to exactly the agreed
// key set (and the in-process fields stay off the wire). Guards accidental
// tag drift — every consumer serves this shape.
func TestWireContractKeys(t *testing.T) {
	full := Validation{
		SignatureID: "sig", DocumentID: "doc", Verdict: VerdictPassed, Format: "F", Level: "L",
		Signer: "S", SignerSerial: "SS", Organization: "O", ContainerForm: "ASiC-E",
		SigningTime: "t1", RevocationTime: "t2", MaxValidityTime: "t3",
		SignedFiles: []string{"f"}, Warnings: []string{"w"}, Errors: []string{"e"},
		Signatures: []Signature{{Verdict: VerdictPassed}}, Pass: true, ReportID: "r",
		ValidatedAt:     "t4",
		SignaturesCount: 1, ValidSignaturesCount: 1, ValidationLevel: "ARCHIVAL_DATA",
	}
	raw, err := json.Marshal(full)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var keys map[string]any
	if err := json.Unmarshal(raw, &keys); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	want := []string{"signatureId", "documentId", "verdict", "format", "level", "signer",
		"signerSerial", "organization", "containerForm", "signingTime", "revocationTime",
		"maxValidityTime", "signedFiles", "warnings", "errors", "signatures", "pass", "reportId",
		"validatedAt"}
	if len(keys) != len(want) {
		t.Fatalf("wire keys: got %d (%v), want %d", len(keys), keys, len(want))
	}
	for _, k := range want {
		if _, ok := keys[k]; !ok {
			t.Errorf("wire key %q missing", k)
		}
	}
}

// FuzzNormalizeReport asserts the untrusted-input invariants: arbitrary bytes
// never panic — they normalize or error — and no answer passes unless it lists
// as many signatures as the report counts.
func FuzzNormalizeReport(f *testing.F) {
	f.Add([]byte(passingReport))
	f.Add([]byte(archivalReport))
	f.Add([]byte("{"))
	f.Add([]byte(`{"data":{}}`))
	f.Add(reportWith(2, 2, "TOTAL-PASSED"))
	f.Fuzz(func(t *testing.T, data []byte) {
		res, err := NormalizeReport(data)
		if err != nil || !res.Pass {
			return
		}
		if n := len(res.Signatures); n == 0 || res.SignaturesCount != n || res.ValidSignaturesCount != n {
			t.Fatalf("passed with %d listed, %d counted, %d valid", n, res.SignaturesCount, res.ValidSignaturesCount)
		}
	})
}

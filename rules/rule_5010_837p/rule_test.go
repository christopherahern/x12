// Copyright 2026 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package rule_5010_837p

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/moov-io/x12/pkg/file"
	"github.com/moov-io/x12/pkg/loops"
	"github.com/moov-io/x12/pkg/util"
	"github.com/stretchr/testify/require"
)

// readSample returns the example file without line breaks.
func readSample(t *testing.T) string {
	t.Helper()

	bs, err := os.ReadFile(filepath.Join("..", "..", "examples", "example_5010_837p", "sample.txt"))
	require.NoError(t, err)

	return strings.NewReplacer("\r", "", "\n", "").Replace(string(bs))
}

// sampleParts returns the envelope of the example file up to ST, the segments
// between ST and SE, and the envelope after SE.
func sampleParts(t *testing.T) (head []string, body []string, tail []string) {
	t.Helper()

	segs := strings.Split(strings.TrimSuffix(readSample(t), "~"), "~")
	require.Greater(t, len(segs), 6)

	// ISA, GS, ST ... SE, GE, IEA
	return segs[:3], segs[3 : len(segs)-3], segs[len(segs)-2:]
}

// build wraps the segments of a transaction set in the envelope of the example file, with the SE count worked out.
func build(t *testing.T, body []string) string {
	t.Helper()

	head, _, tail := sampleParts(t)

	var buf strings.Builder
	for _, seg := range head {
		buf.WriteString(seg + "~")
	}
	for _, seg := range body {
		buf.WriteString(seg + "~")
	}
	buf.WriteString(fmt.Sprintf("SE*%d*000000533~", len(body)+2))
	for _, seg := range tail {
		buf.WriteString(seg + "~")
	}
	return buf.String()
}

// parse reads and validates a file with the rule.
func parse(raw string) (*file.File, error) {
	f := file.NewFile(&InterchangeRule)
	if err := f.Parse(file.NewScanner(strings.NewReader(raw))); err != nil {
		return nil, err
	}
	if err := f.Validate(); err != nil {
		return nil, err
	}
	return f, nil
}

// index returns the position of the nth segment (from 1) which starts with prefix.
func index(t *testing.T, body []string, prefix string, nth int) int {
	t.Helper()

	for i, seg := range body {
		if strings.HasPrefix(seg, prefix) {
			nth--
			if nth == 0 {
				return i
			}
		}
	}
	require.FailNow(t, "segment not found", prefix)
	return -1
}

// after returns a copy of body with segments added after the nth segment which starts with prefix.
func after(t *testing.T, body []string, prefix string, nth int, add ...string) []string {
	t.Helper()

	i := index(t, body, prefix, nth)
	out := append([]string{}, body[:i+1]...)
	out = append(out, add...)
	return append(out, body[i+1:]...)
}

// segmentPaths lists every segment with the names of the loops it sits in, in file order.
func segmentPaths(loop loops.CompositeLoop, parent string) []string {
	var out []string
	for _, seg := range loop.Loop.Segments {
		out = append(out, parent+"/"+util.GetStructName(seg))
	}
	for _, child := range loop.SubLoops {
		path := child.Name()
		if parent != "" {
			path = parent + "/" + path
		}
		out = append(out, segmentPaths(child, path)...)
	}
	return out
}

func transactionPaths(t *testing.T, f *file.File) []string {
	t.Helper()

	require.Len(t, f.Interchanges, 1)
	require.Len(t, f.Interchanges[0].FunctionalGroups, 1)
	require.Len(t, f.Interchanges[0].FunctionalGroups[0].TransactionSets, 1)

	return segmentPaths(f.Interchanges[0].FunctionalGroups[0].TransactionSets[0].Composite, "")
}

func count(values []string, value string) int {
	var n int
	for _, v := range values {
		if v == value {
			n++
		}
	}
	return n
}

func TestRule_Sample(t *testing.T) {
	raw := readSample(t)

	f, err := parse(raw)
	require.NoError(t, err)
	require.Equal(t, raw, f.String())

	// The sample is the same file as one built from its own segments
	_, body, _ := sampleParts(t)
	require.Equal(t, raw, build(t, body))

	paths := transactionPaths(t, f)

	// Eight claims, each under its own subscriber, with eleven service lines between them
	require.Equal(t, 8, count(paths, "2000A/2000B/HL"))
	require.Equal(t, 8, count(paths, "2000A/2000B/2300/CLM"))
	require.Equal(t, 11, count(paths, "2000A/2000B/2300/2400/LX"))
	require.Equal(t, 11, count(paths, "2000A/2000B/2300/2400/SV1"))
	require.Equal(t, 11, count(paths, "2000A/2000B/2300/2400/DTP"))
	require.Equal(t, 0, count(paths, "2000A/2000B/2300/2400/REF"))
}

func TestRule_LineItemControlNumber(t *testing.T) {
	_, body, _ := sampleParts(t)

	// The line item control number follows the service date of the line
	raw := build(t, after(t, body, "DTP*472", 1, "REF*6R*LINE1"))

	f, err := parse(raw)
	require.NoError(t, err)
	require.Equal(t, raw, f.String())

	paths := transactionPaths(t, f)
	require.Equal(t, 11, count(paths, "2000A/2000B/2300/2400/LX"))
	require.Equal(t, 1, count(paths, "2000A/2000B/2300/2400/REF"))

	// A control number on every line
	for nth := 1; nth <= 11; nth++ {
		body = after(t, body, "DTP*472", nth, fmt.Sprintf("REF*6R*LINE%d", nth))
	}
	raw = build(t, body)

	f, err = parse(raw)
	require.NoError(t, err)
	require.Equal(t, raw, f.String())
	require.Equal(t, 11, count(transactionPaths(t, f), "2000A/2000B/2300/2400/REF"))
}

func TestRule_LineSegments(t *testing.T) {
	_, body, _ := sampleParts(t)

	// Every segment of loop 2400 which follows the dates, in the order of the guide
	line := []string{
		"QTY*PT*2",
		"QTY*FL*3",
		"CN1*04*31.96",
		"REF*9B*REPRICED1",
		"REF*9D*ADJUSTED1",
		"REF*G1*AUTH1",
		"REF*6R*LINE1",
		"REF*EW*MAMMO1",
		"REF*X4*34D1234567",
		"REF*F4*34D7654321",
		"REF*BT*BATCH1",
		"REF*9F*REFERRAL1",
		"AMT*T*1.5",
		"AMT*F4*2.25",
		"NTE*ADD*LINE NOTE",
		"NTE*TPO*REPRICER NOTE",
		"HCP*03*25*6.96*REPRICER1*******UN*1",
	}
	raw := build(t, after(t, body, "DTP*472", 1, line...))

	f, err := parse(raw)
	require.NoError(t, err)
	require.Equal(t, raw, f.String())

	paths := transactionPaths(t, f)
	require.Equal(t, 2, count(paths, "2000A/2000B/2300/2400/QTY"))
	require.Equal(t, 1, count(paths, "2000A/2000B/2300/2400/CN1"))
	require.Equal(t, 9, count(paths, "2000A/2000B/2300/2400/REF"))
	require.Equal(t, 2, count(paths, "2000A/2000B/2300/2400/AMT"))
	require.Equal(t, 2, count(paths, "2000A/2000B/2300/2400/NTE"))
	require.Equal(t, 1, count(paths, "2000A/2000B/2300/2400/HCP"))

	// The line keeps its place: the next line follows it
	require.Equal(t, 11, count(paths, "2000A/2000B/2300/2400/LX"))

	// Each segment is accepted on its own
	for _, seg := range line {
		raw := build(t, after(t, body, "DTP*472", 2, seg))

		f, err := parse(raw)
		require.NoError(t, err, seg)
		require.Equal(t, raw, f.String(), seg)
	}

	// Line segments are accepted before a loop of the line
	raw = build(t, after(t, body, "DTP*472", 1, "REF*6R*LINE1", "NM1*82*1*SMITH*ANN****XX*1234567893"))

	f, err = parse(raw)
	require.NoError(t, err)
	require.Equal(t, raw, f.String())
	require.Equal(t, 1, count(transactionPaths(t, f), "2000A/2000B/2300/2400/2420A/NM1"))
}

func TestRule_LineSegmentsRejects(t *testing.T) {
	_, body, _ := sampleParts(t)

	for _, seg := range []string{
		"REF*ZZ*LINE1",      // not a reference of the line
		"AMT*F5*10",         // patient amount paid belongs to the claim
		"NTE*DGN*DIAGNOSIS", // not a note of the line
		"QTY*ZZ*1",          // unknown quantity
		"CN1*10*31.96",      // unknown contract type
		"HCP*99*25",         // unknown pricing methodology
	} {
		_, err := parse(build(t, after(t, body, "DTP*472", 1, seg)))
		require.Error(t, err, seg)
	}

	// The control number comes after the service date, not before
	i := index(t, body, "DTP*472", 1)
	swapped := append([]string{}, body[:i]...)
	swapped = append(swapped, "REF*6R*LINE1", body[i])
	swapped = append(swapped, body[i+1:]...)

	_, err := parse(build(t, swapped))
	require.Error(t, err)
}

// replace returns a copy of body where the nth segment which starts with prefix is replaced.
// Without replacements the segment is removed.
func replace(t *testing.T, body []string, prefix string, nth int, with ...string) []string {
	t.Helper()

	i := index(t, body, prefix, nth)
	out := append([]string{}, body[:i]...)
	out = append(out, with...)
	return append(out, body[i+1:]...)
}

// join returns the parts as one list of segments.
func join(parts ...[]string) []string {
	var out []string
	for _, part := range parts {
		out = append(out, part...)
	}
	return out
}

// sampleShapes returns the parts of the example file a file with other subscribers and patients is made of:
// the segments before the first subscriber, and the first claim of the file.
func sampleShapes(t *testing.T) (header []string, claim []string) {
	t.Helper()

	_, body, _ := sampleParts(t)

	return body[:index(t, body, "HL*2*", 1)], body[index(t, body, "CLM*", 1):index(t, body, "HL*3*", 1)]
}

// subscriber returns loop 2000B without a claim. A subscriber who is the patient has no children.
func subscriber(id string, isPatient bool) []string {
	hl, sbr := "HL*"+id+"*1*22*1", "SBR*P********CI"
	if isPatient {
		hl, sbr = "HL*"+id+"*1*22*0", "SBR*P*18*******CI"
	}
	return []string{
		hl,
		sbr,
		"NM1*IL*1*SMITH*JOHN****MI*505XXXX",
		"N3*2345 NORTH RD",
		"N4*SPRINGFIELD*NY*11111",
		"DMG*D8*19950101*F",
		"NM1*PR*2*BLUE CROSS*****PI*XX123A",
	}
}

// patient returns loops 2000C and 2010CA without a claim.
func patient(id, parent, firstName string) []string {
	return []string{
		"HL*" + id + "*" + parent + "*23*0",
		"PAT*19",
		"NM1*QC*1*SMITH*" + firstName,
		"N3*2345 NORTH RD",
		"N4*SPRINGFIELD*NY*11111",
		"DMG*D8*20100101*M",
	}
}

func TestRule_Patients(t *testing.T) {
	header, claim := sampleShapes(t)

	second := replace(t, claim, "CLM*", 1, "CLM*1029353-04*553.96***11<B<1*Y*A*Y*Y")

	cases := []struct {
		name     string
		body     []string
		expected map[string]int
	}{
		{
			name: "subscriber with a claim of their own",
			body: join(header, subscriber("2", true), claim),
			expected: map[string]int{
				"2000A/2000B/HL":           1,
				"2000A/2000B/2300/CLM":     1,
				"2000A/2000B/2000C/HL":     0,
				"2000A/2000B/2300/2400/LX": 4,
			},
		},
		{
			name: "subscriber with two claims of their own",
			body: join(header, subscriber("2", true), claim, second),
			expected: map[string]int{
				"2000A/2000B/HL":       1,
				"2000A/2000B/2300/CLM": 2,
				"2000A/2000B/2000C/HL": 0,
			},
		},
		{
			name: "subscriber with the claim of one dependent and none of their own",
			body: join(header, subscriber("2", false), patient("3", "2", "BOBBY"), claim),
			expected: map[string]int{
				"2000A/2000B/HL":                   1,
				"2000A/2000B/2300/CLM":             0,
				"2000A/2000B/2000C/HL":             1,
				"2000A/2000B/2000C/PAT":            1,
				"2000A/2000B/2000C/2010CA/NM1":     1,
				"2000A/2000B/2000C/2010CA/N3":      1,
				"2000A/2000B/2000C/2010CA/N4":      1,
				"2000A/2000B/2000C/2010CA/DMG":     1,
				"2000A/2000B/2000C/2010CA/PER":     0,
				"2000A/2000B/2000C/2300/CLM":       1,
				"2000A/2000B/2000C/2300/HI":        1,
				"2000A/2000B/2000C/2300/2310A/NM1": 1,
				"2000A/2000B/2000C/2300/2400/LX":   4,
				"2000A/2000B/2000C/2300/2400/SV1":  4,
				"2000A/2000B/2000C/2300/2400/DTP":  4,
			},
		},
		{
			name: "dependent with two claims",
			body: join(header, subscriber("2", false), patient("3", "2", "BOBBY"), claim, second),
			expected: map[string]int{
				"2000A/2000B/2300/CLM":       0,
				"2000A/2000B/2000C/HL":       1,
				"2000A/2000B/2000C/2300/CLM": 2,
			},
		},
		{
			name: "subscriber with two dependents",
			body: join(header, subscriber("2", false),
				patient("3", "2", "BOBBY"), claim,
				patient("4", "2", "SALLY"), second),
			expected: map[string]int{
				"2000A/2000B/HL":                 1,
				"2000A/2000B/2300/CLM":           0,
				"2000A/2000B/2000C/HL":           2,
				"2000A/2000B/2000C/2010CA/NM1":   2,
				"2000A/2000B/2000C/2300/CLM":     2,
				"2000A/2000B/2000C/2300/2400/LX": 8,
			},
		},
		{
			name: "subscriber with a claim of their own and a dependent",
			body: join(header,
				replace(t, subscriber("2", true), "HL*2*", 1, "HL*2*1*22*1"), claim,
				patient("3", "2", "BOBBY"), second),
			expected: map[string]int{
				"2000A/2000B/HL":                 1,
				"2000A/2000B/2300/CLM":           1,
				"2000A/2000B/2300/2400/LX":       4,
				"2000A/2000B/2000C/HL":           1,
				"2000A/2000B/2000C/2300/CLM":     1,
				"2000A/2000B/2000C/2300/2400/LX": 4,
			},
		},
		{
			name: "subscriber with a claim of their own and two dependents",
			body: join(header,
				replace(t, subscriber("2", true), "HL*2*", 1, "HL*2*1*22*1"), claim,
				patient("3", "2", "BOBBY"), second,
				patient("4", "2", "SALLY"), claim),
			expected: map[string]int{
				"2000A/2000B/2300/CLM":       1,
				"2000A/2000B/2000C/HL":       2,
				"2000A/2000B/2000C/2300/CLM": 2,
			},
		},
		{
			name: "dependent between two subscribers with claims of their own",
			body: join(header,
				subscriber("2", true), claim,
				subscriber("3", false), patient("4", "3", "BOBBY"), second,
				subscriber("5", true), claim),
			expected: map[string]int{
				"2000A/2000B/HL":             3,
				"2000A/2000B/2300/CLM":       2,
				"2000A/2000B/2000C/HL":       1,
				"2000A/2000B/2000C/2300/CLM": 1,
			},
		},
		{
			name: "two subscribers, each with a dependent",
			body: join(header,
				subscriber("2", false), patient("3", "2", "BOBBY"), claim,
				subscriber("4", false), patient("5", "4", "SALLY"), second),
			expected: map[string]int{
				"2000A/2000B/HL":             2,
				"2000A/2000B/2300/CLM":       0,
				"2000A/2000B/2000C/HL":       2,
				"2000A/2000B/2000C/2300/CLM": 2,
			},
		},
		{
			name: "patient with every segment of loops 2000C and 2010CA",
			body: join(header, subscriber("2", false),
				[]string{
					"HL*3*2*23*0",
					"PAT*01****D8*20070119*01*146.5*Y",
					"NM1*QC*1*SMITH*BOBBY*T**JR",
					"N3*2345 NORTH RD*APT 2",
					"N4*SPRINGFIELD*NY*11111",
					"DMG*D8*20100101*M",
					"REF*Y4*CLAIM1",
					"REF*SY*000221111",
					"PER*IC*JANE SMITH*TE*5551234567*EX*12",
				}, claim),
			expected: map[string]int{
				"2000A/2000B/2000C/PAT":        1,
				"2000A/2000B/2000C/2010CA/REF": 2,
				"2000A/2000B/2000C/2010CA/PER": 1,
				"2000A/2000B/2000C/2300/CLM":   1,
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw := build(t, tc.body)

			f, err := parse(raw)
			require.NoError(t, err)
			require.Equal(t, raw, f.String())

			paths := transactionPaths(t, f)
			require.Len(t, paths, len(tc.body))
			for path, n := range tc.expected {
				require.Equal(t, n, count(paths, path), path)
			}
		})
	}
}

func TestRule_PatientsRejects(t *testing.T) {
	header, claim := sampleShapes(t)

	dependent := patient("3", "2", "BOBBY")

	// The file is valid before it is changed
	_, err := parse(build(t, join(header, subscriber("2", false), dependent, claim)))
	require.NoError(t, err)

	cases := []struct {
		name string
		body []string
	}{
		{
			name: "patient loop without a claim",
			body: join(header, subscriber("2", false), dependent),
		},
		{
			name: "patient loop without a claim before the next subscriber",
			body: join(header, subscriber("2", false), dependent, subscriber("4", true), claim),
		},
		{
			name: "first of two patient loops without a claim",
			body: join(header, subscriber("2", false), dependent, patient("4", "2", "SALLY"), claim),
		},
		{
			name: "patient loop without PAT",
			body: join(header, subscriber("2", false), replace(t, dependent, "PAT*", 1), claim),
		},
		{
			name: "patient who is the subscriber",
			body: join(header, subscriber("2", false), replace(t, dependent, "PAT*", 1, "PAT*18"), claim),
		},
		{
			name: "patient loop without a name",
			body: join(header, subscriber("2", false), replace(t, dependent, "NM1*QC*", 1), claim),
		},
		{
			name: "patient named as a subscriber",
			body: join(header, subscriber("2", false),
				replace(t, dependent, "NM1*QC*", 1, "NM1*IL*1*SMITH*BOBBY"), claim),
		},
		{
			name: "patient without an address",
			body: join(header, subscriber("2", false), replace(t, dependent, "N3*", 1), claim),
		},
		{
			name: "patient without a city",
			body: join(header, subscriber("2", false), replace(t, dependent, "N4*", 1), claim),
		},
		{
			name: "patient without a date of birth",
			body: join(header, subscriber("2", false), replace(t, dependent, "DMG*", 1), claim),
		},
		{
			name: "patient level with children",
			body: join(header, subscriber("2", false), replace(t, dependent, "HL*", 1, "HL*3*2*23*1"), claim),
		},
		{
			name: "patient level before the payer of the subscriber",
			body: join(header, replace(t, subscriber("2", false), "NM1*PR*", 1), dependent, claim),
		},
		{
			name: "patient contact without a telephone number",
			body: join(header, subscriber("2", false), dependent, []string{"PER*IC*JANE SMITH*EM*JANE@EXAMPLE.COM"}, claim),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parse(build(t, tc.body))
			require.Error(t, err)
		})
	}
}

// otherPayer returns loops 2320, 2330A and 2330B of a claim: another payer, which has paid.
func otherPayer(payer string, claimLevel ...string) []string {
	return join(
		[]string{"SBR*S*18*GRP1******CI"},
		claimLevel,
		[]string{
			"OI***Y***Y",
			"NM1*IL*1*SMITH****MI*W1234",
			"NM1*PR*2*OTHER PAYER*****PI*" + payer,
		})
}

func TestRule_OtherPayers(t *testing.T) {
	_, body, _ := sampleParts(t)

	// Loop 2320 follows the last provider of the claim, loop 2430 the date of the line
	claimWith := func(claimLevel ...string) []string {
		return after(t, body, "N4*SOMEWHERE*", 1, otherPayer("PAYER2", claimLevel...)...)
	}

	cases := []struct {
		name     string
		body     []string
		expected map[string]int
	}{
		{
			name: "other payer without adjustments",
			body: claimWith(),
			expected: map[string]int{
				"2000A/2000B/2300/2320/SBR":       1,
				"2000A/2000B/2300/2320/CAS":       0,
				"2000A/2000B/2300/2320/OI":        1,
				"2000A/2000B/2300/2320/2330A/NM1": 1,
				"2000A/2000B/2300/2320/2330B/NM1": 1,
			},
		},
		{
			name: "one claim adjustment",
			body: claimWith("CAS*PR*1*50"),
			expected: map[string]int{
				"2000A/2000B/2300/2320/CAS": 1,
			},
		},
		{
			name: "two claim adjustments",
			body: claimWith("CAS*PR*1*50", "CAS*CO*45*100"),
			expected: map[string]int{
				"2000A/2000B/2300/2320/CAS": 2,
			},
		},
		{
			name: "five claim adjustments, the first with six reasons",
			body: claimWith(
				"CAS*PR*1*50*1*2*10*1*3*5*1*4*1*1*5*2*1*6*3*1",
				"CAS*CO*45*100",
				"CAS*OA*23*20",
				"CAS*PI*97*5",
				"CAS*CR*94*1"),
			expected: map[string]int{
				"2000A/2000B/2300/2320/CAS": 5,
			},
		},
		{
			name: "remaining patient liability",
			body: claimWith("AMT*EAF*60"),
			expected: map[string]int{
				"2000A/2000B/2300/2320/AMT": 1,
			},
		},
		{
			name: "payer paid, non-covered and remaining patient liability amounts",
			body: claimWith("CAS*PR*1*50", "CAS*CO*45*100", "AMT*D*300", "AMT*A8*20", "AMT*EAF*60"),
			expected: map[string]int{
				"2000A/2000B/2300/2320/CAS": 2,
				"2000A/2000B/2300/2320/AMT": 3,
				"2000A/2000B/2300/2320/OI":  1,
			},
		},
		{
			name: "payer paid amount and remaining patient liability",
			body: claimWith("AMT*D*300", "AMT*EAF*60"),
			expected: map[string]int{
				"2000A/2000B/2300/2320/AMT": 2,
			},
		},
		{
			name: "two other payers, each with two claim adjustments",
			body: after(t, claimWith("CAS*PR*1*50", "CAS*CO*45*100", "AMT*D*300"), "NM1*PR*2*OTHER PAYER*", 1,
				otherPayer("PAYER3", "CAS*PR*2*10", "CAS*OA*23*300", "AMT*D*40", "AMT*EAF*10")...),
			expected: map[string]int{
				"2000A/2000B/2300/2320/SBR":       2,
				"2000A/2000B/2300/2320/CAS":       4,
				"2000A/2000B/2300/2320/AMT":       3,
				"2000A/2000B/2300/2320/2330B/NM1": 2,
				"2000A/2000B/2300/2400/LX":        11,
			},
		},
		{
			name: "line adjudication with one adjustment",
			body: after(t, claimWith(), "DTP*472*", 1,
				"SVD*PAYER2*20*HC<87086**1",
				"CAS*CO*45*11.96",
				"DTP*573*D8*20070120"),
			expected: map[string]int{
				"2000A/2000B/2300/2400/2430/SVD": 1,
				"2000A/2000B/2300/2400/2430/CAS": 1,
				"2000A/2000B/2300/2400/2430/DTP": 1,
			},
		},
		{
			name: "line adjudication with two adjustments",
			body: after(t, claimWith(), "DTP*472*", 1,
				"SVD*PAYER2*20*HC<87086**1",
				"CAS*CO*45*6.96",
				"CAS*PR*1*5",
				"DTP*573*D8*20070120",
				"AMT*EAF*5"),
			expected: map[string]int{
				"2000A/2000B/2300/2400/2430/SVD": 1,
				"2000A/2000B/2300/2400/2430/CAS": 2,
				"2000A/2000B/2300/2400/2430/AMT": 1,
			},
		},
		{
			name: "line adjudication with five adjustments",
			body: after(t, claimWith(), "DTP*472*", 1,
				"SVD*PAYER2*20*HC<87086**1",
				"CAS*CO*45*2.96*1*253*1*1",
				"CAS*PR*1*5",
				"CAS*OA*23*1",
				"CAS*PI*97*1",
				"CAS*CR*94*1",
				"DTP*573*D8*20070120"),
			expected: map[string]int{
				"2000A/2000B/2300/2400/2430/CAS": 5,
			},
		},
		{
			name: "two line adjudications on one line",
			body: after(t, after(t, claimWith("AMT*D*20"), "NM1*PR*2*OTHER PAYER*", 1, otherPayer("PAYER3", "AMT*D*5")...),
				"DTP*472*", 1,
				"SVD*PAYER2*20*HC<87086**1",
				"CAS*CO*45*6.96",
				"CAS*PR*1*5",
				"DTP*573*D8*20070120",
				"AMT*EAF*5",
				"SVD*PAYER3*5*HC<87086**1",
				"CAS*OA*23*26.96",
				"DTP*573*D8*20070125"),
			expected: map[string]int{
				"2000A/2000B/2300/2320/SBR":      2,
				"2000A/2000B/2300/2400/LX":       11,
				"2000A/2000B/2300/2400/2430/SVD": 2,
				"2000A/2000B/2300/2400/2430/CAS": 3,
				"2000A/2000B/2300/2400/2430/DTP": 2,
				"2000A/2000B/2300/2400/2430/AMT": 1,
			},
		},
		{
			name: "line adjudications on two lines",
			body: after(t, after(t, claimWith(), "DTP*472*", 2,
				"SVD*PAYER2*100*HC<97530<<<<<THERAPY**3",
				"CAS*CO*45*74",
				"DTP*573*D8*20070120"),
				"DTP*472*", 1,
				"SVD*PAYER2*20*HC<87086**1",
				"CAS*CO*45*11.96",
				"DTP*573*D8*20070120"),
			expected: map[string]int{
				"2000A/2000B/2300/2400/2430/SVD": 2,
				"2000A/2000B/2300/2400/LX":       11,
			},
		},
	}

	// Fifteen line adjudications on one line
	fifteen := claimWith()
	for i := 15; i >= 1; i-- {
		fifteen = after(t, fifteen, "DTP*472*", 1,
			fmt.Sprintf("SVD*PAYER%d*1*HC<87086**1", i),
			"CAS*CO*45*1",
			"CAS*PR*1*1",
			"DTP*573*D8*20070120")
	}
	cases = append(cases, struct {
		name     string
		body     []string
		expected map[string]int
	}{
		name: "fifteen line adjudications on one line",
		body: fifteen,
		expected: map[string]int{
			"2000A/2000B/2300/2400/2430/SVD": 15,
			"2000A/2000B/2300/2400/2430/CAS": 30,
			"2000A/2000B/2300/2400/LX":       11,
		},
	})

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw := build(t, tc.body)

			f, err := parse(raw)
			require.NoError(t, err)
			require.Equal(t, raw, f.String())

			paths := transactionPaths(t, f)
			require.Len(t, paths, len(tc.body))
			for path, n := range tc.expected {
				require.Equal(t, n, count(paths, path), path)
			}
		})
	}
}

func TestRule_OtherPayersRejects(t *testing.T) {
	_, body, _ := sampleParts(t)

	claimWith := func(claimLevel ...string) []string {
		return after(t, body, "N4*SOMEWHERE*", 1, otherPayer("PAYER2", claimLevel...)...)
	}
	lineWith := func(adjudication ...string) []string {
		return after(t, claimWith(), "DTP*472*", 1, adjudication...)
	}

	// The file is valid before it is changed
	_, err := parse(build(t, lineWith("SVD*PAYER2*20*HC<87086**1", "CAS*CO*45*11.96", "DTP*573*D8*20070120")))
	require.NoError(t, err)

	cases := []struct {
		name string
		body []string
	}{
		{
			name: "six claim adjustments",
			body: claimWith("CAS*PR*1*50", "CAS*CO*45*100", "CAS*OA*23*20", "CAS*PI*97*5", "CAS*CR*94*1", "CAS*PR*2*1"),
		},
		{
			name: "claim adjustment with an unknown group code",
			body: claimWith("CAS*ZZ*1*50"),
		},
		{
			name: "claim adjustment after the amounts",
			body: claimWith("AMT*D*300", "CAS*PR*1*50"),
		},
		{
			name: "amount the other payer loop does not have",
			body: claimWith("AMT*F5*10"),
		},
		{
			name: "four amounts",
			body: claimWith("AMT*D*300", "AMT*A8*20", "AMT*EAF*60", "AMT*D*1"),
		},
		{
			name: "six line adjustments",
			body: lineWith("SVD*PAYER2*20*HC<87086**1",
				"CAS*PR*1*1", "CAS*CO*45*1", "CAS*OA*23*1", "CAS*PI*97*1", "CAS*CR*94*1", "CAS*PR*2*1",
				"DTP*573*D8*20070120"),
		},
		{
			name: "line adjustment with an unknown group code",
			body: lineWith("SVD*PAYER2*20*HC<87086**1", "CAS*ZZ*45*11.96", "DTP*573*D8*20070120"),
		},
		{
			name: "line adjudication without a date",
			body: lineWith("SVD*PAYER2*20*HC<87086**1", "CAS*CO*45*11.96"),
		},
		{
			name: "second line adjudication without a date",
			body: lineWith("SVD*PAYER2*20*HC<87086**1", "CAS*CO*45*11.96", "DTP*573*D8*20070120",
				"SVD*PAYER3*5*HC<87086**1", "CAS*OA*23*26.96"),
		},
		{
			name: "line adjustment after the date",
			body: lineWith("SVD*PAYER2*20*HC<87086**1", "DTP*573*D8*20070120", "CAS*CO*45*11.96"),
		},
	}

	// Sixteen line adjudications on one line
	sixteen := claimWith()
	for i := 16; i >= 1; i-- {
		sixteen = after(t, sixteen, "DTP*472*", 1,
			fmt.Sprintf("SVD*PAYER%d*1*HC<87086**1", i),
			"DTP*573*D8*20070120")
	}
	cases = append(cases, struct {
		name string
		body []string
	}{name: "sixteen line adjudications on one line", body: sixteen})

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parse(build(t, tc.body))
			require.Error(t, err)
		})
	}
}

func TestRule_Attachments(t *testing.T) {
	_, body, _ := sampleParts(t)

	// Every report type of the guide, on the claim and on the line
	for _, code := range []string{"03", "04", "05", "06", "07", "08", "09", "10", "11", "13", "15", "21", "A3", "A4", "AM", "AS", "B2", "B3", "B4", "BR", "BS", "BT", "CB", "CK", "CT", "D2", "DA", "DB", "DG", "DJ", "DS", "EB", "HC", "HR", "I5", "IR", "LA", "M1", "MT", "NN", "OB", "OC", "OD", "OE", "OX", "OZ", "P4", "P5", "PE", "PN", "PO", "PQ", "PY", "PZ", "RB", "RR", "RT", "RX", "SG", "V5", "XP"} {
		pwk := "PWK*" + code + "*EL***AC*CONTROL1"

		raw := build(t, after(t, after(t, body, "CLM*", 1, pwk), "SV1*", 1, pwk))

		f, err := parse(raw)
		require.NoError(t, err, code)
		require.Equal(t, raw, f.String(), code)

		paths := transactionPaths(t, f)
		require.Equal(t, 1, count(paths, "2000A/2000B/2300/PWK"), code)
		require.Equal(t, 1, count(paths, "2000A/2000B/2300/2400/PWK"), code)
	}

	// "R" is not a report type
	_, err := parse(build(t, after(t, body, "CLM*", 1, "PWK*R*EL***AC*CONTROL1")))
	require.Error(t, err)
	_, err = parse(build(t, after(t, body, "SV1*", 1, "PWK*R*EL***AC*CONTROL1")))
	require.Error(t, err)
}

func TestRule_RenderingProvider(t *testing.T) {
	_, body, _ := sampleParts(t)

	// The rendering provider of the first claim has one secondary identifier
	require.Equal(t, "REF*G2*00228498B", body[index(t, body, "NM1*82*", 1)+1])

	cases := []struct {
		name string
		body []string
		refs int
	}{
		{
			name: "two secondary identifiers",
			body: after(t, body, "REF*G2*00228498B", 1, "REF*LU*LOCATION1"),
			refs: 2,
		},
		{
			name: "four secondary identifiers",
			body: after(t, body, "REF*G2*00228498B", 1, "REF*0B*LICENSE1", "REF*1G*UPIN1", "REF*LU*LOCATION1"),
			refs: 4,
		},
		{
			name: "specialty and four secondary identifiers",
			body: after(t, after(t, body, "REF*G2*00228498B", 1, "REF*0B*LICENSE1", "REF*1G*UPIN1", "REF*LU*LOCATION1"),
				"NM1*82*", 1, "PRV*PE*PXC*207Q00000X"),
			refs: 4,
		},
		{
			name: "no secondary identifier",
			body: replace(t, body, "REF*G2*00228498B", 1),
			refs: 0,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw := build(t, tc.body)

			f, err := parse(raw)
			require.NoError(t, err)
			require.Equal(t, raw, f.String())

			paths := transactionPaths(t, f)
			require.Len(t, paths, len(tc.body))
			require.Equal(t, 8, count(paths, "2000A/2000B/2300/2310B/NM1"))
			// the seven other claims have one each
			require.Equal(t, tc.refs+7, count(paths, "2000A/2000B/2300/2310B/REF"))
			require.Equal(t, 8, count(paths, "2000A/2000B/2300/2310C/NM1"))
		})
	}

	for _, refs := range [][]string{
		{"REF*0B*LICENSE1", "REF*1G*UPIN1", "REF*LU*LOCATION1", "REF*G2*COMMERCIAL2"}, // five
		{"REF*EI*569999999"}, // not an identifier of the rendering provider
	} {
		_, err := parse(build(t, after(t, body, "REF*G2*00228498B", 1, refs...)))
		require.Error(t, err, refs)
	}
}

func TestRule_PayerIdentifiers(t *testing.T) {
	_, body, _ := sampleParts(t)

	cases := []struct {
		name string
		refs []string
	}{
		{name: "one payer identifier", refs: []string{"REF*2U*PAYER1"}},
		{name: "two payer identifiers", refs: []string{"REF*2U*PAYER1", "REF*FY*CLAIMOFFICE1"}},
		{name: "three payer identifiers", refs: []string{"REF*2U*PAYER1", "REF*FY*CLAIMOFFICE1", "REF*NF*NAIC1"}},
		{name: "payer tax identifier", refs: []string{"REF*EI*569999999"}},
		{name: "one billing provider identifier", refs: []string{"REF*G2*COMMERCIAL1"}},
		{name: "billing provider commercial number and location number", refs: []string{"REF*G2*COMMERCIAL1", "REF*LU*LOCATION1"}},
		{name: "billing provider location number and commercial number", refs: []string{"REF*LU*LOCATION1", "REF*G2*COMMERCIAL1"}},
		{
			name: "three payer identifiers and two billing provider identifiers",
			refs: []string{"REF*2U*PAYER1", "REF*FY*CLAIMOFFICE1", "REF*NF*NAIC1", "REF*G2*COMMERCIAL1", "REF*LU*LOCATION1"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			changed := after(t, body, "N4*SOUTH BEACH*", 1, tc.refs...)
			raw := build(t, changed)

			f, err := parse(raw)
			require.NoError(t, err)
			require.Equal(t, raw, f.String())

			paths := transactionPaths(t, f)
			require.Len(t, paths, len(changed))
			require.Equal(t, len(tc.refs), count(paths, "2000A/2000B/2010BB/REF"))
			require.Equal(t, 8, count(paths, "2000A/2000B/2300/CLM"))
		})
	}

	// The reference lists the identifiers of the payer (max 3) and of the billing provider (max 2) at
	// one position, so they come in any order and share one entry of five. The engine cannot hold
	// each kind to its own maximum.
	for _, refs := range [][]string{
		{"REF*G2*COMMERCIAL1", "REF*2U*PAYER1"},
		{"REF*LU*LOCATION1", "REF*2U*PAYER1", "REF*G2*COMMERCIAL1", "REF*FY*CLAIMOFFICE1", "REF*NF*NAIC1"},
	} {
		raw := build(t, after(t, body, "N4*SOUTH BEACH*", 1, refs...))
		f, err := parse(raw)
		require.NoError(t, err, refs)
		require.Equal(t, raw, f.String())
		require.Equal(t, len(refs), count(transactionPaths(t, f), "2000A/2000B/2010BB/REF"))
	}

	for _, refs := range [][]string{
		{"REF*2U*PAYER1", "REF*FY*CLAIMOFFICE1", "REF*NF*NAIC1", "REF*EI*569999999", "REF*G2*COMMERCIAL1", "REF*LU*LOCATION1"}, // six
		{"REF*1G*UPIN1"}, // not an identifier of this loop
	} {
		_, err := parse(build(t, after(t, body, "N4*SOUTH BEACH*", 1, refs...)))
		require.Error(t, err, refs)
	}
}

func TestRule_OrderingProvider(t *testing.T) {
	_, body, _ := sampleParts(t)

	name := "NM1*DK*1*WELBY*MARCUS****XX*1234567893"

	cases := []struct {
		name     string
		loop     []string
		expected map[string]int
	}{
		{
			name:     "name only",
			loop:     []string{name},
			expected: map[string]int{"NM1": 1, "N3": 0, "N4": 0},
		},
		{
			name:     "name and address",
			loop:     []string{name, "N3*1540 SUNDAY DRIVE", "N4*RALEIGH*NC*276076000"},
			expected: map[string]int{"NM1": 1, "N3": 1, "N4": 1},
		},
		{
			name:     "name and secondary identifier",
			loop:     []string{name, "REF*G2*COMMERCIAL1"},
			expected: map[string]int{"NM1": 1, "N3": 0, "REF": 1},
		},
		{
			name:     "name and contact",
			loop:     []string{name, "PER*IC*MARCUS WELBY*TE*8008456592"},
			expected: map[string]int{"NM1": 1, "N3": 0, "PER": 1},
		},
		{
			name: "every segment",
			loop: []string{name, "N3*1540 SUNDAY DRIVE", "N4*RALEIGH*NC*276076000",
				"REF*0B*LICENSE1", "REF*G2*COMMERCIAL1", "PER*IC*MARCUS WELBY*TE*8008456592*EX*12"},
			expected: map[string]int{"NM1": 1, "N3": 1, "N4": 1, "REF": 2, "PER": 1},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			changed := after(t, body, "DTP*472*", 1, tc.loop...)
			raw := build(t, changed)

			f, err := parse(raw)
			require.NoError(t, err)
			require.Equal(t, raw, f.String())

			paths := transactionPaths(t, f)
			require.Len(t, paths, len(changed))
			for seg, n := range tc.expected {
				require.Equal(t, n, count(paths, "2000A/2000B/2300/2400/2420E/"+seg), seg)
			}
			// The next line follows the ordering provider
			require.Equal(t, 11, count(paths, "2000A/2000B/2300/2400/LX"))
		})
	}

	for _, loop := range [][]string{
		{name, "REF*EI*569999999"}, // not an identifier of the ordering provider
		{name, "N3*1540 SUNDAY DRIVE", "N4*RALEIGH*NC*276076000", "REF*G2*COMMERCIAL1", "PER*IC*MARCUS WELBY*TE*8008456592", "PER*IC*MARCUS WELBY*TE*8008456593"}, // two contacts
	} {
		_, err := parse(build(t, after(t, body, "DTP*472*", 1, loop...)))
		require.Error(t, err, loop)
	}
}

func TestRule_ClaimConditions(t *testing.T) {
	_, body, _ := sampleParts(t)

	// The conditions of loop 2300 come before the diagnoses
	require.True(t, strings.HasPrefix(body[index(t, body, "CLM*", 1)+1], "HI*"))

	cases := []struct {
		name string
		add  []string
		crc  int
	}{
		{name: "ambulance certification", add: []string{"CRC*07*Y*01"}, crc: 1},
		{name: "ambulance certification with five conditions", add: []string{"CRC*07*N*04*05*06*07*08"}, crc: 1},
		{name: "three ambulance certifications", add: []string{"CRC*07*Y*01*04", "CRC*07*N*05", "CRC*07*Y*09*12"}, crc: 3},
		{name: "patient condition for vision", add: []string{"CRC*E1*Y*L1"}, crc: 1},
		{name: "patient condition for vision with five conditions", add: []string{"CRC*E2*N*L1*L2*L3*L4*L5"}, crc: 1},
		{name: "three patient conditions for vision", add: []string{"CRC*E1*Y*L1", "CRC*E2*Y*L2", "CRC*E3*N*L3"}, crc: 3},
		{name: "homebound indicator", add: []string{"CRC*75*Y*IH"}, crc: 1},
		{name: "EPSDT referral", add: []string{"CRC*ZZ*Y*ST"}, crc: 1},
		{name: "EPSDT referral with three conditions", add: []string{"CRC*ZZ*Y*AV*S2*ST"}, crc: 1},
		{name: "EPSDT referral which was not given", add: []string{"CRC*ZZ*N*NU"}, crc: 1},
		{name: "homebound indicator and EPSDT referral", add: []string{"CRC*75*Y*IH", "CRC*ZZ*Y*ST"}, crc: 2},
		{name: "ambulance certification and EPSDT referral", add: []string{"CRC*07*Y*01", "CRC*ZZ*Y*ST"}, crc: 2},
		{
			name: "every condition of the claim",
			add: []string{
				"CRC*07*Y*01*04", "CRC*07*N*05", "CRC*07*Y*09*12",
				"CRC*E1*Y*L1", "CRC*E2*Y*L2", "CRC*E3*N*L3",
				"CRC*75*Y*IH",
				"CRC*ZZ*Y*AV*S2*ST",
			},
			crc: 8,
		},
		{
			name: "conditions between the ambulance transport and the diagnoses",
			add: []string{
				"DTP*431*D8*20070110",
				"PWK*OZ*EL***AC*CONTROL1",
				"AMT*F5*10",
				"REF*G1*AUTH1",
				"NTE*ADD*CLAIM NOTE",
				"CR1*LB*140**A*DH*12****TRANSPORT TO HOSPITAL",
				"CRC*07*Y*01*04",
				"CRC*75*Y*IH",
			},
			crc: 2,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			changed := after(t, body, "CLM*", 1, tc.add...)
			raw := build(t, changed)

			f, err := parse(raw)
			require.NoError(t, err)
			require.Equal(t, raw, f.String())

			paths := transactionPaths(t, f)
			require.Len(t, paths, len(changed))
			require.Equal(t, tc.crc, count(paths, "2000A/2000B/2300/CRC"))

			// The diagnoses, the providers and the lines keep their place
			require.Equal(t, 8, count(paths, "2000A/2000B/2300/CLM"))
			require.Equal(t, 8, count(paths, "2000A/2000B/2300/HI"))
			require.Equal(t, 8, count(paths, "2000A/2000B/2300/2310A/NM1"))
			require.Equal(t, 11, count(paths, "2000A/2000B/2300/2400/LX"))
			require.Equal(t, 0, count(paths, "2000A/2000B/2300/2400/CRC"))
		})
	}

	// The repricing of the claim follows the diagnoses
	changed := after(t, after(t, body, "CLM*", 1, "CRC*ZZ*Y*ST"), "HI*", 1, "HCP*03*25*6.96*REPRICER1")
	raw := build(t, changed)

	f, err := parse(raw)
	require.NoError(t, err)
	require.Equal(t, raw, f.String())

	paths := transactionPaths(t, f)
	require.Equal(t, 1, count(paths, "2000A/2000B/2300/CRC"))
	require.Equal(t, 1, count(paths, "2000A/2000B/2300/HCP"))

	for _, add := range [][]string{
		{"CRC*99*Y*01"}, // unknown category
		{"CRC*07*Y*L1"}, // a vision condition on an ambulance certification
		{"CRC*E1*Y*01"}, // an ambulance condition on a vision condition
		{"CRC*75*N*IH"}, // the homebound indicator is a yes
		{"CRC*75*Y*01"}, // not a homebound condition
		{"CRC*ZZ*Y*IH"}, // not an EPSDT condition
		{"CRC*70*Y*65"}, // the hospice employee indicator belongs to the line
		{"CRC*09*Y*38"}, // the DMERC condition indicator belongs to the line
		{"CRC*07*Y*01", "CRC*07*Y*04", "CRC*07*Y*05", "CRC*07*Y*06"}, // four ambulance certifications
		{"CRC*75*Y*IH", "CRC*75*Y*IH"},                               // two homebound indicators
		{"CRC*ZZ*Y*ST", "CRC*ZZ*Y*AV"},                               // two EPSDT referrals
		{"CRC*ZZ*Y*ST", "CRC*75*Y*IH"},                               // the homebound indicator comes first
		{"CRC*07*Y*01", "CR1*LB*140**A*DH*12****TRANSPORT"},          // the ambulance transport comes first
	} {
		_, err := parse(build(t, after(t, body, "CLM*", 1, add...)))
		require.Error(t, err, add)
	}

	// The conditions come before the diagnoses, not after
	_, err = parse(build(t, after(t, body, "HI*", 1, "CRC*ZZ*Y*ST")))
	require.Error(t, err)
}

func TestRule_LineConditions(t *testing.T) {
	_, body, _ := sampleParts(t)

	// The conditions of loop 2400 come before the dates
	require.True(t, strings.HasPrefix(body[index(t, body, "SV1*", 1)+1], "DTP*472*"))

	cases := []struct {
		name string
		add  []string
		crc  int
	}{
		{name: "ambulance certification", add: []string{"CRC*07*Y*01"}, crc: 1},
		{name: "ambulance certification with five conditions", add: []string{"CRC*07*N*04*05*06*07*08"}, crc: 1},
		{name: "three ambulance certifications", add: []string{"CRC*07*Y*01*04", "CRC*07*N*05", "CRC*07*Y*09*12"}, crc: 3},
		{name: "hospice employee indicator", add: []string{"CRC*70*Y*65"}, crc: 1},
		{name: "hospice employee indicator which is a no", add: []string{"CRC*70*N*65"}, crc: 1},
		{name: "DMERC condition indicator", add: []string{"CRC*09*Y*38"}, crc: 1},
		{name: "DMERC condition indicator with two conditions", add: []string{"CRC*09*N*ZV*38"}, crc: 1},
		{name: "hospice employee and DMERC condition indicators", add: []string{"CRC*70*Y*65", "CRC*09*Y*38"}, crc: 2},
		{
			name: "every condition of the line",
			add:  []string{"CRC*07*Y*01*04", "CRC*07*N*05", "CRC*07*Y*09*12", "CRC*70*Y*65", "CRC*09*N*ZV*38"},
			crc:  5,
		},
		{
			name: "conditions between the ambulance transport and the dates",
			add: []string{
				"PWK*OZ*EL***AC*CONTROL1",
				"CR1*LB*140**A*DH*12****TRANSPORT TO HOSPITAL",
				"CRC*07*Y*01*04",
				"CRC*09*Y*38",
			},
			crc: 2,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			changed := after(t, body, "SV1*", 1, tc.add...)
			raw := build(t, changed)

			f, err := parse(raw)
			require.NoError(t, err)
			require.Equal(t, raw, f.String())

			paths := transactionPaths(t, f)
			require.Len(t, paths, len(changed))
			require.Equal(t, tc.crc, count(paths, "2000A/2000B/2300/2400/CRC"))

			// The dates and the other lines keep their place
			require.Equal(t, 11, count(paths, "2000A/2000B/2300/2400/LX"))
			require.Equal(t, 11, count(paths, "2000A/2000B/2300/2400/SV1"))
			require.Equal(t, 11, count(paths, "2000A/2000B/2300/2400/DTP"))
			require.Equal(t, 0, count(paths, "2000A/2000B/2300/CRC"))
		})
	}

	// The segments which follow the dates keep their place too
	changed := after(t, after(t, body, "SV1*", 1, "CRC*70*Y*65"), "DTP*472*", 1,
		"DTP*471*D8*20070118", "QTY*PT*2", "CN1*04*31.96", "REF*6R*LINE1", "AMT*T*1.5", "NTE*ADD*LINE NOTE",
		"HCP*03*25*6.96*REPRICER1", "NM1*82*1*SMITH*ANN****XX*1234567893")
	raw := build(t, changed)

	f, err := parse(raw)
	require.NoError(t, err)
	require.Equal(t, raw, f.String())

	paths := transactionPaths(t, f)
	require.Len(t, paths, len(changed))
	require.Equal(t, 1, count(paths, "2000A/2000B/2300/2400/CRC"))
	require.Equal(t, 12, count(paths, "2000A/2000B/2300/2400/DTP"))
	require.Equal(t, 1, count(paths, "2000A/2000B/2300/2400/REF"))
	require.Equal(t, 1, count(paths, "2000A/2000B/2300/2400/HCP"))
	require.Equal(t, 1, count(paths, "2000A/2000B/2300/2400/2420A/NM1"))

	for _, add := range [][]string{
		{"CRC*99*Y*01"}, // unknown category
		{"CRC*07*Y*65"}, // the hospice condition on an ambulance certification
		{"CRC*70*Y*38"}, // not the hospice condition
		{"CRC*09*Y*65"}, // not a DMERC condition
		{"CRC*E1*Y*L1"}, // the patient condition for vision belongs to the claim
		{"CRC*75*Y*IH"}, // the homebound indicator belongs to the claim
		{"CRC*ZZ*Y*ST"}, // the EPSDT referral belongs to the claim
		{"CRC*07*Y*01", "CRC*07*Y*04", "CRC*07*Y*05", "CRC*07*Y*06"}, // four ambulance certifications
		{"CRC*70*Y*65", "CRC*70*Y*65"},                               // two hospice employee indicators
		{"CRC*09*Y*38", "CRC*09*Y*ZV"},                               // two DMERC condition indicators
		{"CRC*09*Y*38", "CRC*70*Y*65"},                               // the hospice employee indicator comes first
		{"CRC*07*Y*01", "CR1*LB*140**A*DH*12****TRANSPORT"},          // the ambulance transport comes first
	} {
		_, err := parse(build(t, after(t, body, "SV1*", 1, add...)))
		require.Error(t, err, add)
	}

	// The conditions come before the service date, not after
	_, err = parse(build(t, after(t, body, "DTP*472*", 1, "CRC*70*Y*65")))
	require.Error(t, err)
}

func TestRule_ForeignCurrency(t *testing.T) {
	_, body, _ := sampleParts(t)

	cases := []struct {
		name string
		add  []string
	}{
		{name: "currency of the billing provider", add: []string{"CUR*85*CAD"}},
		{name: "specialty and currency of the billing provider", add: []string{"PRV*BI*PXC*207Q00000X", "CUR*85*EUR"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			changed := after(t, body, "HL*1**20*1", 1, tc.add...)
			raw := build(t, changed)

			f, err := parse(raw)
			require.NoError(t, err)
			require.Equal(t, raw, f.String())

			paths := transactionPaths(t, f)
			require.Len(t, paths, len(changed))
			require.Equal(t, 1, count(paths, "2000A/CUR"))
			require.Equal(t, 1, count(paths, "2000A/2010AA/NM1"))
			require.Equal(t, 8, count(paths, "2000A/2000B/2300/CLM"))
		})
	}

	for _, add := range [][]string{
		{"CUR*BY*CAD"},                          // the currency is the billing provider's
		{"CUR*85*CAD", "PRV*BI*PXC*207Q00000X"}, // the specialty comes first
		{"CUR*85*CAD", "CUR*85*EUR"},            // two currencies
	} {
		_, err := parse(build(t, after(t, body, "HL*1**20*1", 1, add...)))
		require.Error(t, err, add)
	}
}

func TestRule_OtherPayerProviders(t *testing.T) {
	_, body, _ := sampleParts(t)

	// Loops 2330C to 2330G follow the other payer. Their NM1 has an entity code and a type only.
	claimWith := func(providers ...string) []string {
		return after(t, after(t, body, "N4*SOMEWHERE*", 1, otherPayer("PAYER2")...),
			"NM1*PR*2*OTHER PAYER*", 1, providers...)
	}

	cases := []struct {
		name      string
		providers []string
		expected  map[string]int
	}{
		{
			name:      "referring provider",
			providers: []string{"NM1*DN*1", "REF*G2*COMMERCIAL1"},
			expected:  map[string]int{"2330C/NM1": 1, "2330C/REF": 1},
		},
		{
			name:      "referring provider and primary care provider",
			providers: []string{"NM1*DN*1", "REF*G2*COMMERCIAL1", "NM1*P3*1", "REF*1G*UPIN1"},
			expected:  map[string]int{"2330C/NM1": 2, "2330C/REF": 2},
		},
		{
			name:      "rendering provider",
			providers: []string{"NM1*82*1", "REF*G2*COMMERCIAL1"},
			expected:  map[string]int{"2330D/NM1": 1, "2330D/REF": 1},
		},
		{
			name:      "rendering provider which is an organization, with three identifiers",
			providers: []string{"NM1*82*2", "REF*0B*LICENSE1", "REF*G2*COMMERCIAL1", "REF*LU*LOCATION1"},
			expected:  map[string]int{"2330D/NM1": 1, "2330D/REF": 3},
		},
		{
			name:      "service facility location",
			providers: []string{"NM1*77*2", "REF*LU*LOCATION1"},
			expected:  map[string]int{"2330E/NM1": 1, "2330E/REF": 1},
		},
		{
			name:      "supervising provider",
			providers: []string{"NM1*DQ*1", "REF*0B*LICENSE1"},
			expected:  map[string]int{"2330F/NM1": 1, "2330F/REF": 1},
		},
		{
			name:      "billing provider",
			providers: []string{"NM1*85*2", "REF*G2*COMMERCIAL1"},
			expected:  map[string]int{"2330G/NM1": 1, "2330G/REF": 1},
		},
		{
			name: "every provider of the other payer",
			providers: []string{
				"NM1*DN*1", "REF*G2*COMMERCIAL1",
				"NM1*82*1", "REF*G2*COMMERCIAL2",
				"NM1*77*2", "REF*G2*COMMERCIAL3",
				"NM1*DQ*1", "REF*G2*COMMERCIAL4",
				"NM1*85*2", "REF*G2*COMMERCIAL5",
			},
			expected: map[string]int{
				"2330A/NM1": 1, "2330B/NM1": 1,
				"2330C/NM1": 1, "2330D/NM1": 1, "2330E/NM1": 1, "2330F/NM1": 1, "2330G/NM1": 1,
				"2330C/REF": 1, "2330D/REF": 1, "2330E/REF": 1, "2330F/REF": 1, "2330G/REF": 1,
			},
		},
		{
			name: "rendering provider after the date and the identifier of the other payer",
			providers: []string{
				"DTP*573*D8*20070120", "REF*2U*PAYER2",
				"NM1*82*1", "REF*G2*COMMERCIAL1",
			},
			expected: map[string]int{"2330B/DTP": 1, "2330B/REF": 1, "2330D/NM1": 1, "2330D/REF": 1},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			changed := claimWith(tc.providers...)
			raw := build(t, changed)

			f, err := parse(raw)
			require.NoError(t, err)
			require.Equal(t, raw, f.String())

			paths := transactionPaths(t, f)
			require.Len(t, paths, len(changed))
			for path, n := range tc.expected {
				require.Equal(t, n, count(paths, "2000A/2000B/2300/2320/"+path), path)
			}
			// The lines follow the other payer
			require.Equal(t, 11, count(paths, "2000A/2000B/2300/2400/LX"))
		})
	}

	for _, providers := range [][]string{
		{"NM1*82*1"},                     // a provider of the other payer has an identifier
		{"NM1*DN*1", "REF*LU*LOCATION1"}, // not an identifier of a referring provider
		{"NM1*77*2", "REF*1G*UPIN1"},     // not an identifier of a service facility
		{"NM1*85*2", "REF*0B*LICENSE1"},  // not an identifier of a billing provider
		{"NM1*85*2", "REF*G2*C1", "REF*LU*L1", "REF*G2*C2", "REF*LU*L2"},     // four identifiers
		{"NM1*82*1", "REF*G2*COMMERCIAL1", "NM1*DN*1", "REF*G2*COMMERCIAL2"}, // the referring provider comes first
		{"NM1*82*1", "REF*G2*COMMERCIAL1", "NM1*82*1", "REF*G2*COMMERCIAL2"}, // two rendering providers
		{"NM1*71*1", "REF*G2*COMMERCIAL1"},                                   // an attending provider is institutional
	} {
		_, err := parse(build(t, claimWith(providers...)))
		require.Error(t, err, providers)
	}
}

// The first segment of a loop is mandatory in the guide: a loop without it is not a loop.
func TestRule_LeadSegments(t *testing.T) {
	_, body, _ := sampleParts(t)

	// The sample is valid before it is changed
	_, err := parse(build(t, body))
	require.NoError(t, err)

	cases := []struct {
		name string
		body []string
	}{
		{
			name: "claim without CLM",
			body: replace(t, body, "CLM*", 1),
		},
		{
			name: "pay-to address without a name (loop 2010AB)",
			body: replace(t, body, "NM1*87*", 1),
		},
		{
			name: "address of a provider without a name (loop 2310C)",
			body: replace(t, body, "NM1*77*", 1),
		},
		{
			name: "identification of a provider without a name (loop 2310A)",
			body: replace(t, body, "NM1*DN*", 1),
		},
		{
			name: "identification of a line provider without a name (loop 2420)",
			body: after(t, body, "DTP*472", 1, "REF*0B*SYN12345"),
		},
		{
			name: "address of a line provider without a name (loop 2420)",
			body: after(t, body, "DTP*472", 1, "N3*1 SAMPLE ROAD", "N4*SAMPLETOWN*NY*11111"),
		},
		{
			name: "line adjudication date without SVD (loop 2430)",
			body: after(t, body, "DTP*472", 1, "DTP*573*D8*20070120"),
		},
		{
			name: "adjustment of a form without LQ (loop 2440)",
			body: after(t, body, "DTP*472", 1, "CAS*CO*45*10.00"),
		},
		{
			name: "other subscriber without SBR (loop 2320)",
			body: after(t, body, "N4*SOMEWHERE", 1,
				"OI***Y***Y",
				"NM1*IL*1*SMITH*JANE****MI*606XXXX",
				"NM1*PR*2*OTHER PLAN*****PI*YY123B"),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parse(build(t, tc.body))
			require.Error(t, err)
		})
	}
}

// Loops 2010AC, 2010BA and 2010CA follow the reference: the segments it lists at one position come in any order.
func TestRule_SubscriberAndPatientIdentifiers(t *testing.T) {
	header, claim := sampleShapes(t)
	_, body, _ := sampleParts(t)

	sub := subscriber("2", true)
	subscriberWith := func(add ...string) []string {
		return join(header, after(t, sub, "DMG*", 1, add...), claim)
	}
	patientWith := func(add ...string) []string {
		return join(header, subscriber("2", false), patient("3", "2", "TED"), add, claim)
	}
	payToPlan := func(refs ...string) []string {
		return after(t, body, "N4*CHARLOTTE*", 1, join([]string{
			"NM1*PE*2*RECOVERY PLAN*****PI*PLAN9",
			"N3*2 PLAN PLAZA",
			"N4*RALEIGH*NC*27601",
		}, refs)...)
	}

	accepts := []struct {
		name string
		body []string
		path string
		n    int
	}{
		{
			name: "subscriber contact is a PER",
			body: subscriberWith("PER*IC*JANE SMITH*TE*5551234567*EX*12"),
			path: "2000A/2000B/2010BA/PER", n: 1,
		},
		{
			name: "subscriber identification, claim number and contact",
			body: subscriberWith("REF*SY*000221111", "REF*Y4*CLAIM1", "PER*IC**TE*5551234567"),
			path: "2000A/2000B/2010BA/REF", n: 2,
		},
		{
			name: "claim number before the identification of the subscriber",
			body: subscriberWith("REF*Y4*CLAIM1", "REF*SY*000221111"),
			path: "2000A/2000B/2010BA/REF", n: 2,
		},
		{
			name: "patient identifier before the claim number",
			body: patientWith("REF*SY*000221111", "REF*Y4*CLAIM1"),
			path: "2000A/2000B/2000C/2010CA/REF", n: 2,
		},
		{
			name: "pay-to plan with its tax identification",
			body: payToPlan("REF*EI*569999998"),
			path: "2000A/2010AC/REF", n: 1,
		},
		{
			name: "pay-to plan with its tax identification before the secondary identification",
			body: payToPlan("REF*EI*569999998", "REF*2U*PLAN9"),
			path: "2000A/2010AC/REF", n: 2,
		},
		{
			name: "pay-to plan with its secondary identification before the tax identification",
			body: payToPlan("REF*2U*PLAN9", "REF*EI*569999998"),
			path: "2000A/2010AC/REF", n: 2,
		},
	}
	for _, tc := range accepts {
		t.Run(tc.name, func(t *testing.T) {
			raw := build(t, tc.body)

			f, err := parse(raw)
			require.NoError(t, err)
			require.Equal(t, raw, f.String())

			paths := transactionPaths(t, f)
			require.Len(t, paths, len(tc.body))
			require.Equal(t, tc.n, count(paths, tc.path))
		})
	}

	rejects := []struct {
		name string
		body []string
	}{
		{
			name: "subscriber contact written as a REF",
			body: subscriberWith("REF*IC*JANE SMITH*TE*5551234567"),
		},
		{
			name: "two subscriber contacts",
			body: subscriberWith("PER*IC**TE*5551234567", "PER*IC**TE*5551234568"),
		},
		{
			name: "three references of a subscriber",
			body: subscriberWith("REF*SY*000221111", "REF*Y4*CLAIM1", "REF*Y4*CLAIM2"),
		},
		{
			name: "three references of a patient",
			body: patientWith("REF*Y4*CLAIM1", "REF*SY*000221111", "REF*1W*MEMBER1"),
		},
		{
			name: "pay-to plan without a reference (the tax identification is mandatory)",
			body: payToPlan(),
		},
		{
			name: "pay-to plan with three references",
			body: payToPlan("REF*2U*PLAN9", "REF*EI*569999998", "REF*FY*OFFICE1"),
		},
	}
	for _, tc := range rejects {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parse(build(t, tc.body))
			require.Error(t, err)
		})
	}
}

// The claim loops follow the reference: the dates and the references of a claim come in any order.
func TestRule_ClaimDatesAndReferences(t *testing.T) {
	_, body, _ := sampleParts(t)

	claimWith := func(add ...string) []string {
		return after(t, body, "CLM*", 1, add...)
	}
	otherPayerWith := func(add ...string) []string {
		return after(t, after(t, body, "N4*SOMEWHERE*", 1, otherPayer("PAYER2")...), "NM1*PR*2*OTHER PAYER*", 1, add...)
	}

	everyDate := []string{
		"DTP*431*D8*20070101", "DTP*454*D8*20070102", "DTP*304*D8*20070103", "DTP*453*D8*20070104",
		"DTP*439*D8*20070105", "DTP*484*D8*20070106", "DTP*455*D8*20070107", "DTP*471*D8*20070108",
		"DTP*314*RD8*20070101-20070109", "DTP*297*D8*20070110", "DTP*296*D8*20070111", "DTP*435*D8*20070112",
		"DTP*096*D8*20070113", "DTP*090*D8*20070114", "DTP*091*D8*20070115", "DTP*444*D8*20070116", "DTP*050*D8*20070117",
	}
	everyReference := []string{
		"REF*4N*1", "REF*F5*N", "REF*EW*MAMMO1", "REF*9F*REFERRAL1", "REF*G1*AUTH1", "REF*F8*PAYERCLAIM1", "REF*X4*34D1234567",
		"REF*9A*REPRICED1", "REF*9C*ADJUSTED1", "REF*LX*IDE1", "REF*D9*CLEARINGHOUSE1", "REF*EA*RECORD1", "REF*P4*DEMO1", "REF*1J*CPO1",
	}
	reversed := func(in []string) []string {
		out := make([]string, 0, len(in))
		for i := len(in) - 1; i >= 0; i-- {
			out = append(out, in[i])
		}
		return out
	}

	accepts := []struct {
		name string
		body []string
		path string
		n    int
	}{
		{name: "every date of a claim in the order of the guide", body: claimWith(everyDate...), path: "2300/DTP", n: 17},
		{name: "every date of a claim in the opposite order", body: claimWith(reversed(everyDate)...), path: "2300/DTP", n: 17},
		{name: "admission date before the onset of the illness", body: claimWith("DTP*435*D8*20070112", "DTP*431*D8*20070101"), path: "2300/DTP", n: 2},
		{name: "assumed and relinquished care dates", body: claimWith("DTP*090*D8*20070114", "DTP*091*D8*20070115"), path: "2300/DTP", n: 2},
		{name: "every reference of a claim in the order of the guide", body: claimWith(everyReference...), path: "2300/REF", n: 14},
		{name: "every reference of a claim in the opposite order", body: claimWith(reversed(everyReference)...), path: "2300/REF", n: 14},
		{name: "medical record number before the service authorization exception code", body: claimWith("REF*EA*RECORD1", "REF*4N*1"), path: "2300/REF", n: 2},
		{
			name: "three identifications of a referring provider",
			body: after(t, body, "REF*1G*T32418", 1, "REF*0B*LICENSE1", "REF*G2*COMMERCIAL1"),
			// two more than the one of each of the eight claims
			path: "2300/2310A/REF", n: 10,
		},
		{
			name: "references of another payer in the order of the guide",
			body: otherPayerWith("REF*2U*PAYER2", "REF*FY*OFFICE2", "REF*G1*AUTH2", "REF*9F*REFERRAL2", "REF*T4*Y", "REF*F8*CLAIM2"),
			path: "2300/2320/2330B/REF", n: 6,
		},
		{
			name: "claim control number of another payer before its identifier",
			body: otherPayerWith("REF*F8*CLAIM2", "REF*2U*PAYER2"),
			path: "2300/2320/2330B/REF", n: 2,
		},
		{
			name: "two identifications of the billing provider of another payer",
			body: otherPayerWith("NM1*85*2", "REF*G2*COMMERCIAL1", "REF*LU*LOCATION1"),
			path: "2300/2320/2330G/REF", n: 2,
		},
	}
	for _, tc := range accepts {
		t.Run(tc.name, func(t *testing.T) {
			raw := build(t, tc.body)

			f, err := parse(raw)
			require.NoError(t, err)
			require.Equal(t, raw, f.String())

			paths := transactionPaths(t, f)
			require.Len(t, paths, len(tc.body))
			require.Equal(t, tc.n, count(paths, "2000A/2000B/"+tc.path))
		})
	}

	rejects := []struct {
		name string
		body []string
	}{
		{name: "eighteen dates of a claim", body: claimWith(append(append([]string{}, everyDate...), "DTP*431*D8*20070118")...)},
		{name: "date with a qualifier the guide does not list", body: claimWith("DTP*472*D8*20070118")},
		{name: "fifteen references of a claim", body: claimWith(append(append([]string{}, everyReference...), "REF*EA*RECORD2")...)},
		{name: "reference with a qualifier the guide does not list", body: claimWith("REF*ZZ*1")},
		{
			name: "four identifications of a referring provider",
			body: after(t, body, "REF*1G*T32418", 1, "REF*0B*LICENSE1", "REF*G2*COMMERCIAL1", "REF*G2*COMMERCIAL2"),
		},
		{
			name: "other subscriber without OI",
			body: after(t, body, "N4*SOMEWHERE*", 1,
				"SBR*S*18*GRP1******CI",
				"NM1*IL*1*SMITH****MI*W1234",
				"NM1*PR*2*OTHER PAYER*****PI*PAYER2"),
		},
		{
			name: "seven references of another payer",
			body: otherPayerWith("REF*2U*PAYER2", "REF*FY*OFFICE2", "REF*G1*AUTH2", "REF*9F*REFERRAL2", "REF*T4*Y", "REF*F8*CLAIM2", "REF*NF*NAIC2"),
		},
		{
			name: "three identifications of the billing provider of another payer",
			body: otherPayerWith("NM1*85*2", "REF*G2*COMMERCIAL1", "REF*LU*LOCATION1", "REF*G2*COMMERCIAL2"),
		},
	}
	for _, tc := range rejects {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parse(build(t, tc.body))
			require.Error(t, err)
		})
	}
}

// The line loops follow the reference: the segments it lists at one position come in any order.
func TestRule_LineDatesAndAttachments(t *testing.T) {
	_, body, _ := sampleParts(t)

	afterService := func(add ...string) []string {
		return after(t, body, "SV1*", 1, add...)
	}
	afterDate := func(add ...string) []string {
		return after(t, body, "DTP*472", 1, add...)
	}

	otherDates := []string{
		"DTP*471*D8*20070101", "DTP*607*D8*20070102", "DTP*463*D8*20070103", "DTP*461*D8*20070104", "DTP*304*D8*20070105",
		"DTP*738*D8*20070106", "DTP*739*D8*20070107", "DTP*011*D8*20070108", "DTP*455*D8*20070109", "DTP*454*D8*20070110",
	}

	accepts := []struct {
		name string
		body []string
		path string
		n    int
	}{
		{name: "every date of a line in the order of the guide", body: afterDate(otherDates...), path: "2400/DTP", n: 21},
		{
			name: "initial treatment date before the prescription date",
			body: afterDate("DTP*454*D8*20070110", "DTP*471*D8*20070101"),
			path: "2400/DTP", n: 13,
		},
		{
			name: "certificate of medical necessity before another attachment",
			body: afterService("PWK*CT*AB", "PWK*OZ*BM"),
			path: "2400/PWK", n: 2,
		},
		{
			name: "ten attachments and a certificate of medical necessity",
			body: afterService("PWK*OZ*BM", "PWK*OZ*BM", "PWK*OZ*BM", "PWK*OZ*BM", "PWK*OZ*BM",
				"PWK*OZ*BM", "PWK*OZ*BM", "PWK*OZ*BM", "PWK*OZ*BM", "PWK*OZ*BM", "PWK*CT*AB"),
			path: "2400/PWK", n: 11,
		},
		{
			name: "two referring providers of a line (loop 2420F)",
			// The rule keeps no name for this provider (NM103 to NM107 are marked as not used)
			body: afterDate("NM1*DN*1******XX*1234567893", "NM1*P3*1******XX*1234567894"),
			path: "2400/2420F/NM1", n: 2,
		},
		{
			// The supporting documentation (FRM) of a form has no segment in this library
			name: "two form identification codes of a line (loop 2440)",
			body: afterDate("LQ*UT*01.02", "LQ*UT*04.04"),
			path: "2400/2440/LQ", n: 2,
		},
	}
	for _, tc := range accepts {
		t.Run(tc.name, func(t *testing.T) {
			raw := build(t, tc.body)

			f, err := parse(raw)
			require.NoError(t, err)
			require.Equal(t, raw, f.String())

			paths := transactionPaths(t, f)
			require.Len(t, paths, len(tc.body))
			require.Equal(t, tc.n, count(paths, "2000A/2000B/2300/"+tc.path))
		})
	}

	rejects := []struct {
		name string
		body []string
	}{
		{name: "line without a service date", body: replace(t, body, "DTP*472", 1, "DTP*471*D8*20070101")},
		{name: "prescription date before the service date", body: replace(t, body, "DTP*472", 1, "DTP*471*D8*20070101", "DTP*472*D8*20070118")},
		{name: "two service dates", body: afterDate("DTP*472*D8*20070119")},
		{name: "eleven other dates of a line", body: afterDate(append(append([]string{}, otherDates...), "DTP*471*D8*20070111")...)},
		{
			name: "twelve attachments of a line",
			body: afterService("PWK*OZ*BM", "PWK*OZ*BM", "PWK*OZ*BM", "PWK*OZ*BM", "PWK*OZ*BM", "PWK*OZ*BM",
				"PWK*OZ*BM", "PWK*OZ*BM", "PWK*OZ*BM", "PWK*OZ*BM", "PWK*CT*AB", "PWK*CT*AB"),
		},
		{name: "three referring providers of a line", body: afterDate("NM1*DN*1******XX*1234567893", "NM1*P3*1******XX*1234567894", "NM1*DN*1******XX*1234567895")},
		{name: "adjustment in loop 2440, which the reference does not have", body: afterDate("LQ*UT*01.02", "CAS*CO*Y")},
	}
	for _, tc := range rejects {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parse(build(t, tc.body))
			require.Error(t, err)
		})
	}

	// Loop 2410 follows the reference, but its first segment (LIN) has no segment in this library,
	// so the loop is never matched: only the rule can be checked
	require.Equal(t, "CTP", L2410Rule[1].Name)
	require.Equal(t, "REQUIRED", L2410Rule[1].Mask)
	require.Equal(t, "REF", L2410Rule[2].Name)
	require.Equal(t, 1, L2410Rule[2].Repeat())
	require.Len(t, L2440Rule, 1)
}

// The guide is sent as 005010X222A1, and the reference gives it the identifier 005010X222A2.
// Both are accepted in GS08 and ST03.
func TestRule_Versions(t *testing.T) {
	require.Equal(t, "837P(005010X222A1 / X222A2)", InterchangeRule.Name)
	require.Equal(t, []string{"005010X222A1", "005010X222A2"}, InterchangeRule.Group.GS.Elements["08"].AcceptValues)
	require.Equal(t, []string{"005010X222A1", "005010X222A2"}, InterchangeRule.Group.Trans.ST.Elements["03"].AcceptValues)

	raw := readSample(t)
	const gs08, st03 = "*X*005010X222A1~", "ST*837*000000533*005010X222A1~"
	require.Equal(t, 1, strings.Count(raw, gs08))
	require.Equal(t, 1, strings.Count(raw, st03))

	for _, g := range []string{"005010X222A1", "005010X222A2"} {
		for _, s := range []string{"005010X222A1", "005010X222A2"} {
			t.Run("GS08 "+g+" ST03 "+s, func(t *testing.T) {
				changed := strings.Replace(strings.Replace(raw, gs08, "*X*"+g+"~", 1), st03, "ST*837*000000533*"+s+"~", 1)

				f, err := parse(changed)
				require.NoError(t, err)
				require.Equal(t, changed, f.String())
			})
		}
	}

	for _, version := range []string{"005010X223A2", "005010X223A3", "005010X222", "005010X224A2", "004010X098A1"} {
		t.Run("GS08 "+version, func(t *testing.T) {
			_, err := parse(strings.Replace(raw, gs08, "*X*"+version+"~", 1))
			require.Error(t, err)
		})
		t.Run("ST03 "+version, func(t *testing.T) {
			_, err := parse(strings.Replace(raw, st03, "ST*837*000000533*"+version+"~", 1))
			require.Error(t, err)
		})
	}
}

// Descriptions are the names the reference gives the segments.
func TestRule_Descriptions(t *testing.T) {
	require.Equal(t, "BILLING PROVIDER HIERARCHICAL LEVEL - 2000A", L2000ARule[0].Description)
	require.Equal(t, "BILLING PROVIDER TAX IDENTIFICATION - 2010AA", L2010AARule[3].Description)
	require.Equal(t, "BILLING PROVIDER UPIN/LICENSE INFORMATION - 2010AA", L2010AARule[4].Description)
	require.Equal(t, "SUBSCRIBER NAME - 2010BA", L2010BARule[0].Description)
	require.Equal(t, "PATIENT NAME - 2010CA", L2010CARule[0].Description)
	require.Equal(t, "CONTRACT INFORMATION - 2300", L2300Rule[3].Description)
	require.Equal(t, "OTHER PAYER RENDERING PROVIDER - 2330D", L2330DRule[0].Description)
	require.Equal(t, "PROFESSIONAL SERVICE - 2400", L2400Rule[1].Description)
	require.Equal(t, "LINE ADJUDICATION INFORMATION - 2430", L2430Rule[0].Description)
	require.Equal(t, "FORM IDENTIFICATION CODE - 2440", L2440Rule[0].Description)
}

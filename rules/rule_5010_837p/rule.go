// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

// 005010X222A1 / 005010X222A2
//
// The structure follows the Stedi reference for the guide, which labels it 005010X222A2:
// https://www.stedi.com/edi/hipaa/transaction-set/837-Q1
// The guide is sent as 005010X222A1 in GS08 and ST03. Both are accepted.
//
// Where the reference lists several segments with one ID at one position of a loop, it does not
// fix their order. The engine matches the entries of a loop in the order listed, so such segments
// share one entry: its repeat count is the sum of their maximum uses and its qualifiers are the
// union of theirs. A mandatory segment among them keeps an entry of its own, which comes first.
// The comment above the entry names each segment of the reference with its own maximum use,
// which the engine cannot enforce.

package rule_5010_837p

import "github.com/moov-io/x12/pkg/rules"

var L1000ARule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "NM1",
		Description: "SUBMITTER NAME - 1000A",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"41"}},
			"02": {AcceptValues: []string{"1", "2"}},
			"04": {Mask: rules.MASK_OPTIONAL},
			"05": {Mask: rules.MASK_OPTIONAL},
			"06": {Mask: rules.MASK_NOTUSED},
			"07": {Mask: rules.MASK_NOTUSED},
			"08": {AcceptValues: []string{"46"}},
		},
	},
	1: rules.SegmentRule{
		Name:        "PER",
		Description: "SUBMITTER EDI CONTACT INFORMATION - 1000A",
		RepeatCount: 2,
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"IC"}},
			"03": {AcceptValues: []string{"TE"}},
			"05": {AcceptValues: []string{"EM"}, Mask: rules.MASK_OPTIONAL},
			"06": {Mask: rules.MASK_OPTIONAL},
			"07": {Mask: rules.MASK_NOTUSED},
			"08": {Mask: rules.MASK_NOTUSED},
		},
	},
}

var L1000BRule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "NM1",
		Description: "RECEIVER NAME - 1000B",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"40"}},
			"02": {AcceptValues: []string{"2"}},
			"04": {Mask: rules.MASK_NOTUSED},
			"05": {Mask: rules.MASK_NOTUSED},
			"06": {Mask: rules.MASK_NOTUSED},
			"07": {Mask: rules.MASK_NOTUSED},
			"08": {AcceptValues: []string{"46"}},
		},
	},
}

var L2000ARule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "HL",
		Description: "BILLING PROVIDER HIERARCHICAL LEVEL - 2000A",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"02": {Mask: rules.MASK_NOTUSED},
			"03": {AcceptValues: []string{"20"}},
			"04": {AcceptValues: []string{"1"}},
		},
	},
	1: rules.SegmentRule{
		Name:        "PRV",
		Description: "BILLING PROVIDER SPECIALTY INFORMATION - 2000A",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"BI"}},
			"02": {AcceptValues: []string{"PXC"}},
		},
	},
	2: rules.SegmentRule{
		Name:        "CUR",
		Description: "FOREIGN CURRENCY INFORMATION - 2000A",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"85"}},
			"02": {Mask: rules.MASK_REQUIRED},
		},
	},
}

var L2010AARule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "NM1",
		Description: "BILLING PROVIDER NAME - 2010AA",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"85"}},
			"02": {AcceptValues: []string{"1", "2"}},
			"04": {Mask: rules.MASK_OPTIONAL},
			"05": {Mask: rules.MASK_OPTIONAL},
			"06": {Mask: rules.MASK_OPTIONAL},
			"07": {Mask: rules.MASK_NOTUSED},
		},
	},
	1: rules.SegmentRule{
		Name:        "N3",
		Description: "BILLING PROVIDER ADDRESS - 2010AA",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"02": {Mask: rules.MASK_OPTIONAL},
		},
	},
	2: rules.SegmentRule{
		Name:        "N4",
		Description: "BILLING PROVIDER CITY, STATE, ZIP CODE - 2010AA",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED},
			"02": {Mask: rules.MASK_OPTIONAL},
			"03": {Mask: rules.MASK_OPTIONAL},
			"04": {Mask: rules.MASK_OPTIONAL},
			"05": {Mask: rules.MASK_NOTUSED},
			"06": {Mask: rules.MASK_NOTUSED},
			"07": {Mask: rules.MASK_OPTIONAL},
		},
	},
	3: rules.SegmentRule{
		Name:        "REF",
		Description: "BILLING PROVIDER TAX IDENTIFICATION - 2010AA",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"EI", "SY"}},
		},
	},
	4: rules.SegmentRule{
		Name:        "REF",
		Description: "BILLING PROVIDER UPIN/LICENSE INFORMATION - 2010AA",
		RepeatCount: 2,
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"0B", "1G"}},
		},
	},
	5: rules.SegmentRule{
		Name:        "PER",
		Description: "BILLING PROVIDER CONTACT INFORMATION - 2010AA",
		RepeatCount: 2,
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"IC"}},
			"02": {Mask: rules.MASK_OPTIONAL},
			"03": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"EM", "FX", "TE"}},
			"04": {Mask: rules.MASK_REQUIRED},
			"05": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"EX", "EM", "FX", "TE"}},
			"06": {Mask: rules.MASK_OPTIONAL},
			"07": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"EX", "EM", "FX", "TE"}},
			"08": {Mask: rules.MASK_OPTIONAL},
		},
	},
}

var L2010ABRule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "NM1",
		Description: "PAY-TO ADDRESS NAME - 2010AB",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"87"}},
			"02": {AcceptValues: []string{"1", "2"}},
			"03": {Mask: rules.MASK_NOTUSED},
			"04": {Mask: rules.MASK_NOTUSED},
			"05": {Mask: rules.MASK_NOTUSED},
			"06": {Mask: rules.MASK_NOTUSED},
			"08": {Mask: rules.MASK_NOTUSED},
			"09": {Mask: rules.MASK_NOTUSED},
		},
	},
	1: rules.SegmentRule{
		Name:        "N3",
		Description: "PAY-TO ADDRESS - ADDRESS - 2010AB",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"02": {Mask: rules.MASK_OPTIONAL},
		},
	},
	2: rules.SegmentRule{
		Name:        "N4",
		Mask:        rules.MASK_REQUIRED,
		Description: "PAY-TO ADDRESS CITY, STATE, ZIP CODE - 2010AB",
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED},
			"02": {Mask: rules.MASK_OPTIONAL},
			"03": {Mask: rules.MASK_OPTIONAL},
			"04": {Mask: rules.MASK_OPTIONAL},
			"05": {Mask: rules.MASK_NOTUSED},
			"06": {Mask: rules.MASK_NOTUSED},
			"07": {Mask: rules.MASK_OPTIONAL},
		},
	},
}

var L2010ACRule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "NM1",
		Description: "PAY-TO PLAN NAME - 2010AC",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"PE"}},
			"02": {AcceptValues: []string{"2"}},
			"03": {Mask: rules.MASK_NOTUSED},
			"04": {Mask: rules.MASK_NOTUSED},
			"05": {Mask: rules.MASK_NOTUSED},
			"06": {Mask: rules.MASK_NOTUSED},
			"08": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"PI", "XV"}},
			"09": {Mask: rules.MASK_REQUIRED},
		},
	},
	1: rules.SegmentRule{
		Name:        "N3",
		Description: "PAY-TO PLAN ADDRESS - 2010AC",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"02": {Mask: rules.MASK_OPTIONAL},
		},
	},
	2: rules.SegmentRule{
		Name:        "N4",
		Description: "PAY-TO PLAN CITY, STATE, ZIP CODE - 2010AC",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED},
			"02": {Mask: rules.MASK_OPTIONAL},
			"03": {Mask: rules.MASK_OPTIONAL},
			"04": {Mask: rules.MASK_OPTIONAL},
			"05": {Mask: rules.MASK_NOTUSED},
			"06": {Mask: rules.MASK_NOTUSED},
			"07": {Mask: rules.MASK_OPTIONAL},
		},
	},
	// One entry for the two REF segments the reference lists at this position, in any order:
	//   Pay-to Plan Secondary Identification (REF01 2U, FY, NF): optional, max 1
	//   Pay-To Plan Tax Identification Number (REF01 EI): mandatory, max 1
	// The entry asks for one REF or more. The engine cannot ask for the tax identification among them.
	3: rules.SegmentRule{
		Name:        "REF",
		Description: "PAY-TO PLAN SECONDARY IDENTIFICATION / PAY-TO PLAN TAX IDENTIFICATION NUMBER - 2010AC",
		RepeatCount: 2,
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"2U", "FY", "NF", "EI"}},
		},
	},
}

var L2000BRule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "HL",
		Description: "SUBSCRIBER HIERARCHICAL LEVEL - 2000B",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"03": {AcceptValues: []string{"22"}},
			"04": {AcceptValues: []string{"0", "1"}},
		},
	},
	1: rules.SegmentRule{
		Name:        "SBR",
		Description: "SUBSCRIBER INFORMATION - 2000B",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"A", "B", "C", "D", "E", "F", "G", "H", "P", "S", "T", "U"}},
			"02": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"18"}},
			"03": {Mask: rules.MASK_OPTIONAL},
			"04": {Mask: rules.MASK_OPTIONAL},
			"05": {Mask: rules.MASK_OPTIONAL},
			"06": {Mask: rules.MASK_NOTUSED},
			"07": {Mask: rules.MASK_NOTUSED},
			"08": {Mask: rules.MASK_NOTUSED},
			"09": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"11", "12", "13", "14", "15", "16", "17", "AM", "BL", "CH", "CI", "DS", "FI", "HM", "LM", "MA", "MB", "MC", "OF", "TV", "VA", "WC", "ZZ"}},
		},
	},
	2: rules.SegmentRule{
		Name:        "PAT",
		Description: "PATIENT INFORMATION - 2000B",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_NOTUSED},
			"02": {Mask: rules.MASK_NOTUSED},
			"03": {Mask: rules.MASK_NOTUSED},
			"04": {Mask: rules.MASK_NOTUSED},
			"05": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"D8"}},
			"06": {Mask: rules.MASK_OPTIONAL},
			"07": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"01"}},
			"08": {Mask: rules.MASK_NOTUSED},
			"09": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"Y"}},
		},
	},
}

var L2010BARule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "NM1",
		Description: "SUBSCRIBER NAME - 2010BA",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"IL"}},
			"02": {AcceptValues: []string{"1"}},
			"04": {Mask: rules.MASK_OPTIONAL},
			"05": {Mask: rules.MASK_OPTIONAL},
			"06": {Mask: rules.MASK_NOTUSED},
			"07": {Mask: rules.MASK_OPTIONAL},
			"08": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"II", "MI"}},
			"09": {Mask: rules.MASK_REQUIRED},
		},
	},
	1: rules.SegmentRule{
		Name:        "N3",
		Description: "SUBSCRIBER ADDRESS - 2010BA",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"02": {Mask: rules.MASK_OPTIONAL},
		},
	},
	2: rules.SegmentRule{
		Name:        "N4",
		Description: "SUBSCRIBER CITY, STATE, ZIP CODE - 2010BA",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED},
			"02": {Mask: rules.MASK_OPTIONAL},
			"03": {Mask: rules.MASK_OPTIONAL},
			"04": {Mask: rules.MASK_OPTIONAL},
			"05": {Mask: rules.MASK_NOTUSED},
			"06": {Mask: rules.MASK_NOTUSED},
			"07": {Mask: rules.MASK_OPTIONAL},
		},
	},
	3: rules.SegmentRule{
		Name:        "DMG",
		Description: "SUBSCRIBER DEMOGRAPHIC INFORMATION - 2010BA",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"D8"}},
			"03": {AcceptValues: []string{"F", "M", "U"}},
		},
	},
	// One entry for the two REF segments the reference lists at this position, in any order:
	//   Subscriber Secondary Identification (REF01 SY): optional, max 1
	//   Property and Casualty Claim Number (REF01 Y4): optional, max 1
	4: rules.SegmentRule{
		Name:        "REF",
		Description: "SUBSCRIBER SECONDARY IDENTIFICATION / PROPERTY AND CASUALTY CLAIM NUMBER - 2010BA",
		RepeatCount: 2,
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"SY", "Y4"}},
			"02": {Mask: rules.MASK_REQUIRED},
		},
	},
	5: rules.SegmentRule{
		Name:        "PER",
		Description: "PROPERTY AND CASUALTY SUBSCRIBER CONTACT INFORMATION - 2010BA",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"IC"}},
			"02": {Mask: rules.MASK_OPTIONAL},
			"03": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"TE"}},
			"04": {Mask: rules.MASK_REQUIRED},
			"05": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"EX"}},
			"06": {Mask: rules.MASK_OPTIONAL},
			"07": {Mask: rules.MASK_NOTUSED},
			"08": {Mask: rules.MASK_NOTUSED},
		},
	},
}

var L2010BBRule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "NM1",
		Description: "PAYER NAME - 2010BB",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"PR"}},
			"02": {AcceptValues: []string{"2"}},
			"04": {Mask: rules.MASK_NOTUSED},
			"05": {Mask: rules.MASK_NOTUSED},
			"06": {Mask: rules.MASK_NOTUSED},
			"07": {Mask: rules.MASK_NOTUSED},
			"08": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"PI", "XV"}},
			"09": {Mask: rules.MASK_REQUIRED},
		},
	},
	1: rules.SegmentRule{
		Name:        "N3",
		Description: "PAYER ADDRESS - 2010BB",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"02": {Mask: rules.MASK_OPTIONAL},
		},
	},
	2: rules.SegmentRule{
		Name:        "N4",
		Description: "PAYER CITY, STATE, ZIP CODE - 2010BB",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED},
			"02": {Mask: rules.MASK_OPTIONAL},
			"03": {Mask: rules.MASK_OPTIONAL},
			"04": {Mask: rules.MASK_OPTIONAL},
			"05": {Mask: rules.MASK_NOTUSED},
			"06": {Mask: rules.MASK_NOTUSED},
			"07": {Mask: rules.MASK_OPTIONAL},
		},
	},
	// One entry for the two REF segments the reference lists at this position, in any order:
	//   Payer Secondary Identification (REF01 2U, EI, FY, NF): optional, max 3
	//   Billing Provider Secondary Identification (REF01 G2, LU): optional, max 2
	3: rules.SegmentRule{
		Name:        "REF",
		Description: "PAYER SECONDARY IDENTIFICATION / BILLING PROVIDER SECONDARY IDENTIFICATION - 2010BB",
		RepeatCount: 5,
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"2U", "EI", "FY", "NF", "G2", "LU"}},
			"02": {Mask: rules.MASK_REQUIRED},
		},
	},
}

var L2300Rule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "CLM",
		Description: "CLAIM INFORMATION - 2300",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"03": {Mask: rules.MASK_NOTUSED},
			"04": {Mask: rules.MASK_NOTUSED},
			"05": {
				Mask: rules.MASK_REQUIRED,
				Composite: rules.ElementSetRule{
					"02": {AcceptValues: []string{"B"}},
				},
			},
			"06": {AcceptValues: []string{"Y", "N"}},
			"07": {AcceptValues: []string{"A", "B", "C"}},
			"08": {AcceptValues: []string{"N", "W", "Y"}},
			"09": {AcceptValues: []string{"I", "Y"}},
			"10": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"P"}},
			"11": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"01": {AcceptValues: []string{"AA", "EM", "OA"}},
					"02": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"AA", "EM", "OA"}},
					"03": {Mask: rules.MASK_NOTUSED, AcceptValues: []string{"AA", "EM", "OA"}},
					"04": {Mask: rules.MASK_OPTIONAL},
					"05": {Mask: rules.MASK_OPTIONAL},
				},
			},
			"12": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"02", "03", "05", "09"}},
			"13": {Mask: rules.MASK_NOTUSED},
			"14": {Mask: rules.MASK_NOTUSED},
			"15": {Mask: rules.MASK_NOTUSED},
			"16": {Mask: rules.MASK_NOTUSED},
			"17": {Mask: rules.MASK_NOTUSED},
			"18": {Mask: rules.MASK_NOTUSED},
			"19": {Mask: rules.MASK_NOTUSED},
			"20": {Mask: rules.MASK_OPTIONAL},
		},
	},
	// One entry for the sixteen DTP segments the reference lists at this position, in any order
	// (all optional; 15 with max 1 and one with max 2, so 17 in all):
	//   Date - Onset of Current Illness or Symptom (DTP01 431): max 1
	//   Date - Initial Treatment Date (DTP01 454): max 1
	//   Date - Last Seen Date (DTP01 304): max 1
	//   Date - Acute Manifestation (DTP01 453): max 1
	//   Date - Accident (DTP01 439): max 1
	//   Date - Last Menstrual Period (DTP01 484): max 1
	//   Date - Last X-ray Date (DTP01 455): max 1
	//   Date - Hearing and Vision Prescription Date (DTP01 471): max 1
	//   Date - Disability Dates (DTP01 314, 360, 361): max 1
	//   Date - Last Worked (DTP01 297): max 1
	//   Date - Authorized Return to Work (DTP01 296): max 1
	//   Date - Admission (DTP01 435): max 1
	//   Date - Discharge (DTP01 096): max 1
	//   Date - Assumed and Relinquished Care Dates (DTP01 090, 091): max 2
	//   Date - Property and Casualty Date of First Contact (DTP01 444): max 1
	//   Date - Repricer Received Date (DTP01 050): max 1
	1: rules.SegmentRule{
		Name:        "DTP",
		Description: "CLAIM DATES - 2300",
		RepeatCount: 17,
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"431", "454", "304", "453", "439", "484", "455", "471", "314", "360", "361", "297", "296", "435", "096", "090", "091", "444", "050"}},
			"02": {AcceptValues: []string{"D8", "RD8"}},
		},
	},
	2: rules.SegmentRule{
		Name:        "PWK",
		Description: "CLAIM SUPPLEMENTAL INFORMATION - 2300",
		RepeatCount: 10,
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"03", "04", "05", "06", "07", "08", "09", "10", "11", "13", "15", "21", "A3", "A4", "AM", "AS", "B2", "B3", "B4", "BR", "BS", "BT", "CB", "CK", "CT", "D2", "DA", "DB", "DG", "DJ", "DS", "EB", "HC", "HR", "I5", "IR", "LA", "M1", "MT", "NN", "OB", "OC", "OD", "OE", "OX", "OZ", "P4", "P5", "PE", "PN", "PO", "PQ", "PY", "PZ", "RB", "RR", "RT", "RX", "SG", "V5", "XP"}},
			"02": {AcceptValues: []string{"AA", "BM", "EL", "EM", "FT", "FX"}},
			"03": {Mask: rules.MASK_NOTUSED},
			"04": {Mask: rules.MASK_NOTUSED},
			"05": {Mask: rules.MASK_OPTIONAL},
			"06": {Mask: rules.MASK_OPTIONAL},
		},
	},
	3: rules.SegmentRule{
		Name:        "CN1",
		Description: "CONTRACT INFORMATION - 2300",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"01", "02", "03", "04", "05", "06", "09"}},
			"02": {Mask: rules.MASK_OPTIONAL},
			"03": {Mask: rules.MASK_OPTIONAL},
			"05": {Mask: rules.MASK_OPTIONAL},
			"06": {Mask: rules.MASK_OPTIONAL},
		},
	},
	4: rules.SegmentRule{
		Name:        "AMT",
		Description: "PATIENT AMOUNT PAID - 2300",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"F5"}},
		},
	},
	// One entry for the fourteen REF segments the reference lists at this position, in any order
	// (all optional, each with max 1, so 14 in all):
	//   Service Authorization Exception Code (REF01 4N; REF02 1 to 7)
	//   Mandatory Medicare (Section 4081) Crossover Indicator (REF01 F5; REF02 Y or N)
	//   Mammography Certification Number (REF01 EW)
	//   Referral Number (REF01 9F)
	//   Prior Authorization (REF01 G1)
	//   Payer Claim Control Number (REF01 F8)
	//   Clinical Laboratory Improvement Amendment (CLIA) Number (REF01 X4)
	//   Repriced Claim Number (REF01 9A)
	//   Adjusted Repriced Claim Number (REF01 9C)
	//   Investigational Device Exemption Number (REF01 LX)
	//   Claim Identifier For Transmission Intermediaries (REF01 D9)
	//   Medical Record Number (REF01 EA)
	//   Demonstration Project Identifier (REF01 P4)
	//   Care Plan Oversight (REF01 1J)
	// The engine cannot check REF02 by qualifier.
	5: rules.SegmentRule{
		Name:        "REF",
		Description: "CLAIM REFERENCE IDENTIFICATION - 2300",
		RepeatCount: 14,
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"4N", "F5", "EW", "9F", "G1", "F8", "X4", "9A", "9C", "LX", "D9", "EA", "P4", "1J"}},
		},
	},
	6: rules.SegmentRule{
		Name:        "K3",
		Description: "FILE INFORMATION - 2300",
		RepeatCount: 10,
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED},
		},
	},
	7: rules.SegmentRule{
		Name:        "NTE",
		Description: "CLAIM NOTE - 2300",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"ADD", "CER", "DCP", "DGN", "TPO"}},
		},
	},
	8: rules.SegmentRule{
		Name:        "CR1",
		Description: "AMBULANCE TRANSPORT INFORMATION - 2300",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"LB"}, Mask: rules.MASK_OPTIONAL},
			"02": {Mask: rules.MASK_OPTIONAL},
			"03": {Mask: rules.MASK_NOTUSED},
			"04": {AcceptValues: []string{"A", "B", "C", "D", "E"}},
			"05": {AcceptValues: []string{"DH"}},
			"07": {Mask: rules.MASK_NOTUSED},
			"08": {Mask: rules.MASK_NOTUSED},
			"09": {Mask: rules.MASK_OPTIONAL},
			"10": {Mask: rules.MASK_OPTIONAL},
		},
	},
	9: rules.SegmentRule{
		Name:        "CR2",
		Description: "SPINAL MANIPULATION SERVICE INFORMATION - 2300",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_NOTUSED},
			"02": {Mask: rules.MASK_NOTUSED},
			"03": {Mask: rules.MASK_NOTUSED},
			"04": {Mask: rules.MASK_NOTUSED},
			"05": {Mask: rules.MASK_NOTUSED},
			"06": {Mask: rules.MASK_NOTUSED},
			"07": {Mask: rules.MASK_NOTUSED},
			"08": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"A", "C", "D", "E", "F", "G", "M"}},
			"09": {Mask: rules.MASK_NOTUSED},
			"10": {Mask: rules.MASK_OPTIONAL},
			"11": {Mask: rules.MASK_OPTIONAL},
			"12": {Mask: rules.MASK_NOTUSED, AcceptValues: []string{"Y", "N"}},
		},
	},
	// The reference lists the four CRC segments at one position. They keep an entry each, in the order
	// of the reference, because their codes differ by kind: another order is not accepted.
	10: rules.SegmentRule{
		Name:        "CRC",
		Description: "AMBULANCE CERTIFICATION - 2300",
		RepeatCount: 3,
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"07"}},
			"02": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"N", "Y"}},
			"03": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"01", "04", "05", "06", "07", "08", "09", "12"}},
			"04": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"01", "04", "05", "06", "07", "08", "09", "12"}},
			"05": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"01", "04", "05", "06", "07", "08", "09", "12"}},
			"06": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"01", "04", "05", "06", "07", "08", "09", "12"}},
			"07": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"01", "04", "05", "06", "07", "08", "09", "12"}},
		},
	},
	11: rules.SegmentRule{
		Name:        "CRC",
		Description: "PATIENT CONDITION INFORMATION: VISION - 2300",
		RepeatCount: 3,
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"E1", "E2", "E3"}},
			"02": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"N", "Y"}},
			"03": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"L1", "L2", "L3", "L4", "L5"}},
			"04": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"L1", "L2", "L3", "L4", "L5"}},
			"05": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"L1", "L2", "L3", "L4", "L5"}},
			"06": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"L1", "L2", "L3", "L4", "L5"}},
			"07": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"L1", "L2", "L3", "L4", "L5"}},
		},
	},
	12: rules.SegmentRule{
		Name:        "CRC",
		Description: "HOMEBOUND INDICATOR - 2300",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"75"}},
			"02": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"Y"}},
			"03": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"IH"}},
			"04": {Mask: rules.MASK_NOTUSED},
			"05": {Mask: rules.MASK_NOTUSED},
			"06": {Mask: rules.MASK_NOTUSED},
			"07": {Mask: rules.MASK_NOTUSED},
		},
	},
	13: rules.SegmentRule{
		Name:        "CRC",
		Description: "EPSDT REFERRAL - 2300",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"ZZ"}},
			"02": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"N", "Y"}},
			"03": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"AV", "NU", "S2", "ST"}},
			"04": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"AV", "NU", "S2", "ST"}},
			"05": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"AV", "NU", "S2", "ST"}},
			"06": {Mask: rules.MASK_NOTUSED},
			"07": {Mask: rules.MASK_NOTUSED},
		},
	},
	14: rules.SegmentRule{
		Name:        "HI",
		Description: "HEALTH CARE DIAGNOSIS CODE - 2300",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {
				Mask: rules.MASK_REQUIRED,
				Composite: rules.ElementSetRule{
					"01": {AcceptValues: []string{"ABK", "BK"}},
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
					"08": {Mask: rules.MASK_NOTUSED},
					"09": {Mask: rules.MASK_NOTUSED},
				},
			},
			"02": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
					"08": {Mask: rules.MASK_NOTUSED},
					"09": {Mask: rules.MASK_NOTUSED},
				},
			},
			"03": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"01": {AcceptValues: []string{"ABF", "BF"}},
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
				},
			},
			"04": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"01": {AcceptValues: []string{"ABF", "BF"}},
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
				},
			},
			"05": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"01": {AcceptValues: []string{"ABF", "BF"}},
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
				},
			},
			"06": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"01": {AcceptValues: []string{"ABF", "BF"}},
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
				},
			},
			"07": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"01": {AcceptValues: []string{"ABF", "BF"}},
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
				},
			},
			"08": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"01": {AcceptValues: []string{"ABF", "BF"}},
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
				},
			},
			"09": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"01": {AcceptValues: []string{"ABF", "BF"}},
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
				},
			},
			"10": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"01": {AcceptValues: []string{"ABF", "BF"}},
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
				},
			},
			"11": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"01": {AcceptValues: []string{"ABF", "BF"}},
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
				},
			},
			"12": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"01": {AcceptValues: []string{"ABF", "BF"}},
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
				},
			},
		},
	},
	15: rules.SegmentRule{
		Name:        "HI",
		Description: "ANESTHESIA RELATED PROCEDURE - 2300",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {
				Composite: rules.ElementSetRule{
					"01": {AcceptValues: []string{"BP"}},
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
					"08": {Mask: rules.MASK_NOTUSED},
					"09": {Mask: rules.MASK_NOTUSED},
				},
			},
			"02": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"01": {AcceptValues: []string{"BO"}},
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
					"08": {Mask: rules.MASK_NOTUSED},
					"09": {Mask: rules.MASK_NOTUSED},
				},
			},
			"03": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
				},
			},
			"04": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
				},
			},
			"05": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
				},
			},
			"06": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
				},
			},
			"07": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
				},
			},
			"08": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
				},
			},
			"09": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
				},
			},
			"10": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
				},
			},
			"11": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
				},
			},
			"12": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
				},
			},
		},
	},
	16: rules.SegmentRule{
		Name:        "HI",
		Description: "CONDITION INFORMATION - 2300",
		Mask:        rules.MASK_OPTIONAL,
		RepeatCount: 2,
		Elements: rules.ElementSetRule{
			"01": {
				Mask: rules.MASK_REQUIRED,
				Composite: rules.ElementSetRule{
					"01": {AcceptValues: []string{"BG"}},
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
					"08": {Mask: rules.MASK_NOTUSED},
					"09": {Mask: rules.MASK_NOTUSED},
				},
			},
			"02": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"01": {AcceptValues: []string{"BG"}},
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
					"08": {Mask: rules.MASK_NOTUSED},
					"09": {Mask: rules.MASK_NOTUSED},
				},
			},
			"03": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"01": {AcceptValues: []string{"BG"}},
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
				},
			},
			"04": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"01": {AcceptValues: []string{"BG"}},
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
				},
			},
			"05": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"01": {AcceptValues: []string{"BG"}},
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
				},
			},
			"06": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"01": {AcceptValues: []string{"BG"}},
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
				},
			},
			"07": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"01": {AcceptValues: []string{"BG"}},
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
				},
			},
			"08": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"01": {AcceptValues: []string{"BG"}},
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
				},
			},
			"09": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"01": {AcceptValues: []string{"BG"}},
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
				},
			},
			"10": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"01": {AcceptValues: []string{"BG"}},
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
				},
			},
			"11": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"01": {AcceptValues: []string{"BG"}},
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
				},
			},
			"12": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"01": {AcceptValues: []string{"BG"}},
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
				},
			},
		},
	},
	17: rules.SegmentRule{
		Name:        "HCP",
		Description: "CLAIM PRICING/REPRICING INFORMATION - 2300",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"00", "01", "02", "03", "04", "05", "07", "08", "09", "10", "11", "12", "13", "14"}},
			"02": {Mask: rules.MASK_REQUIRED},
			"03": {Mask: rules.MASK_OPTIONAL},
			"04": {Mask: rules.MASK_OPTIONAL},
			"05": {Mask: rules.MASK_OPTIONAL},
			"06": {Mask: rules.MASK_OPTIONAL},
			"07": {Mask: rules.MASK_OPTIONAL},
			"08": {Mask: rules.MASK_NOTUSED},
			"09": {Mask: rules.MASK_NOTUSED},
			"10": {Mask: rules.MASK_NOTUSED},
			"11": {Mask: rules.MASK_NOTUSED},
			"12": {Mask: rules.MASK_NOTUSED},
			"13": {Mask: rules.MASK_OPTIONAL},
			"14": {Mask: rules.MASK_OPTIONAL},
			"15": {Mask: rules.MASK_OPTIONAL},
		},
	},
}

var L2310ARule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "NM1",
		Description: "REFERRING PROVIDER NAME - 2310A",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"DN", "P3"}},
			"02": {AcceptValues: []string{"1"}},
			"04": {Mask: rules.MASK_OPTIONAL},
			"05": {Mask: rules.MASK_OPTIONAL},
			"06": {Mask: rules.MASK_OPTIONAL},
			"07": {Mask: rules.MASK_OPTIONAL},
			"08": {Mask: rules.MASK_OPTIONAL},
			"09": {Mask: rules.MASK_OPTIONAL},
		},
	},
	1: rules.SegmentRule{
		Name:        "REF",
		Description: "REFERRING PROVIDER SECONDARY IDENTIFICATION - 2310A",
		RepeatCount: 3,
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"0B", "1G", "G2"}},
		},
	},
}

var L2310BRule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "NM1",
		Description: "RENDERING PROVIDER NAME - 2310B",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"82"}},
			"02": {AcceptValues: []string{"1", "2"}},
			"04": {Mask: rules.MASK_OPTIONAL},
			"05": {Mask: rules.MASK_OPTIONAL},
			"06": {Mask: rules.MASK_NOTUSED},
			"07": {Mask: rules.MASK_OPTIONAL},
			"08": {Mask: rules.MASK_OPTIONAL},
			"09": {Mask: rules.MASK_OPTIONAL},
		},
	},
	1: rules.SegmentRule{
		Name:        "PRV",
		Description: "RENDERING PROVIDER SPECIALTY INFORMATION - 2310B",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"PE"}},
			"02": {AcceptValues: []string{"PXC"}},
		},
	},
	2: rules.SegmentRule{
		Name:        "REF",
		Description: "RENDERING PROVIDER SECONDARY IDENTIFICATION - 2310B",
		RepeatCount: 4,
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"0B", "1G", "G2", "LU"}},
		},
	},
}

var L2310CRule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "NM1",
		Description: "SERVICE FACILITY LOCATION NAME - 2310C",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"77"}},
			"02": {AcceptValues: []string{"2"}},
			"04": {Mask: rules.MASK_NOTUSED},
			"05": {Mask: rules.MASK_NOTUSED},
			"06": {Mask: rules.MASK_NOTUSED},
			"07": {Mask: rules.MASK_NOTUSED},
			"08": {Mask: rules.MASK_OPTIONAL},
			"09": {Mask: rules.MASK_OPTIONAL},
		},
	},
	1: rules.SegmentRule{
		Name:        "N3",
		Description: "SERVICE FACILITY LOCATION ADDRESS - 2310C",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"02": {Mask: rules.MASK_OPTIONAL},
		},
	},
	2: rules.SegmentRule{
		Name:        "N4",
		Description: "SERVICE FACILITY LOCATION CITY, STATE, ZIP CODE - 2310C",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"02": {Mask: rules.MASK_OPTIONAL},
			"03": {Mask: rules.MASK_OPTIONAL},
		},
	},
	3: rules.SegmentRule{
		Name:        "REF",
		Description: "SERVICE FACILITY LOCATION SECONDARY IDENTIFICATION - 2310C",
		RepeatCount: 3,
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"0B", "G2", "LU"}},
		},
	},
	4: rules.SegmentRule{
		Name:        "PER",
		Description: "SERVICE FACILITY CONTACT INFORMATION - 2310C",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"IC"}},
			"02": {Mask: rules.MASK_OPTIONAL},
			"03": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"TE"}},
			"04": {Mask: rules.MASK_OPTIONAL},
			"05": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"EX"}},
			"06": {Mask: rules.MASK_OPTIONAL},
			"07": {Mask: rules.MASK_OPTIONAL},
			"08": {Mask: rules.MASK_OPTIONAL},
		},
	},
}

var L2310DRule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "NM1",
		Description: "SUPERVISING PROVIDER NAME - 2310D",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"DQ"}},
			"02": {AcceptValues: []string{"1"}},
			"04": {Mask: rules.MASK_OPTIONAL},
			"05": {Mask: rules.MASK_OPTIONAL},
			"06": {Mask: rules.MASK_OPTIONAL},
			"07": {Mask: rules.MASK_OPTIONAL},
			"08": {Mask: rules.MASK_OPTIONAL},
			"09": {Mask: rules.MASK_OPTIONAL},
		},
	},
	1: rules.SegmentRule{
		Name:        "REF",
		Description: "SUPERVISING PROVIDER SECONDARY IDENTIFICATION - 2310D",
		RepeatCount: 4,
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"0B", "1G", "G2", "LU"}},
		},
	},
}

var L2310ERule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "NM1",
		Description: "AMBULANCE PICK-UP LOCATION - 2310E",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"PW"}},
			"02": {AcceptValues: []string{"2"}},
			"04": {Mask: rules.MASK_NOTUSED},
			"05": {Mask: rules.MASK_NOTUSED},
			"06": {Mask: rules.MASK_NOTUSED},
			"07": {Mask: rules.MASK_NOTUSED},
			"08": {Mask: rules.MASK_OPTIONAL},
			"09": {Mask: rules.MASK_OPTIONAL},
		},
	},
	1: rules.SegmentRule{
		Name:        "N3",
		Description: "AMBULANCE PICK-UP LOCATION ADDRESS - 2310E",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"02": {Mask: rules.MASK_OPTIONAL},
		},
	},
	2: rules.SegmentRule{
		Name:        "N4",
		Description: "AMBULANCE PICK-UP LOCATION CITY, STATE, ZIP CODE - 2310E",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"02": {Mask: rules.MASK_OPTIONAL},
			"03": {Mask: rules.MASK_OPTIONAL},
		},
	},
}

var L2310FRule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "NM1",
		Description: "AMBULANCE DROP-OFF LOCATION - 2310F",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"45"}},
			"02": {AcceptValues: []string{"2"}},
			"04": {Mask: rules.MASK_NOTUSED},
			"05": {Mask: rules.MASK_NOTUSED},
			"06": {Mask: rules.MASK_NOTUSED},
			"07": {Mask: rules.MASK_NOTUSED},
			"08": {Mask: rules.MASK_OPTIONAL},
			"09": {Mask: rules.MASK_OPTIONAL},
		},
	},
	1: rules.SegmentRule{
		Name:        "N3",
		Description: "AMBULANCE DROP-OFF LOCATION ADDRESS - 2310F",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"02": {Mask: rules.MASK_OPTIONAL},
		},
	},
	2: rules.SegmentRule{
		Name:        "N4",
		Description: "AMBULANCE DROP-OFF LOCATION CITY, STATE, ZIP CODE - 2310F",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"02": {Mask: rules.MASK_OPTIONAL},
			"03": {Mask: rules.MASK_OPTIONAL},
		},
	},
}

var L2320Rule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "SBR",
		Description: "OTHER SUBSCRIBER INFORMATION - 2320",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"A", "B", "C", "D", "E", "F", "G", "H", "P", "S", "T", "U"}},
			"02": {AcceptValues: []string{"01", "18", "19", "20", "21", "39", "40", "53", "G8"}},
			"03": {Mask: rules.MASK_OPTIONAL},
			"04": {Mask: rules.MASK_OPTIONAL},
			"05": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"12", "13", "14", "15", "16", "41", "42", "43", "47"}},
			"06": {Mask: rules.MASK_NOTUSED},
			"07": {Mask: rules.MASK_NOTUSED},
			"08": {Mask: rules.MASK_NOTUSED},
			"09": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"11", "12", "13", "14", "15", "16", "17", "AM", "BL", "CH", "CI", "DS", "FI", "HM", "LM", "MA", "MB", "MC", "OF", "TV", "VA", "WC", "ZZ"}},
		},
	},
	1: rules.SegmentRule{
		Name:        "CAS",
		Description: "CLAIM LEVEL ADJUSTMENTS - 2320",
		RepeatCount: 5,
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"CO", "CR", "OA", "PI", "PR"}},
		},
	},
	// One entry for the three AMT segments the reference lists at this position, in any order:
	//   Coordination of Benefits (COB) Payer Paid Amount (AMT01 D): optional, max 1
	//   Coordination of Benefits (COB) Total Non-Covered Amount (AMT01 A8): optional, max 1
	//   Remaining Patient Liability (AMT01 EAF): optional, max 1
	2: rules.SegmentRule{
		Name:        "AMT",
		Description: "COORDINATION OF BENEFITS (COB) AMOUNTS - 2320",
		RepeatCount: 3,
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"D", "A8", "EAF"}},
			"02": {Mask: rules.MASK_REQUIRED},
			"03": {Mask: rules.MASK_NOTUSED},
		},
	},
	3: rules.SegmentRule{
		Name:        "OI",
		Description: "OTHER INSURANCE COVERAGE INFORMATION - 2320",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_NOTUSED},
			"02": {Mask: rules.MASK_NOTUSED},
			"03": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"N", "W", "Y"}},
			"04": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"P"}},
			"05": {Mask: rules.MASK_NOTUSED},
			"06": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"I", "Y"}},
		},
	},
	4: rules.SegmentRule{
		Name:        "MOA",
		Description: "OUTPATIENT ADJUDICATION INFORMATION - 2320",
		Mask:        rules.MASK_OPTIONAL,
		Elements:    rules.ElementSetRule{},
	},
}

var L2330ARule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "NM1",
		Description: "OTHER SUBSCRIBER NAME - 2330A",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"IL"}},
			"02": {AcceptValues: []string{"1", "2"}},
			"04": {Mask: rules.MASK_NOTUSED},
			"05": {Mask: rules.MASK_NOTUSED},
			"06": {Mask: rules.MASK_NOTUSED},
			"07": {Mask: rules.MASK_NOTUSED},
			"08": {Mask: rules.MASK_OPTIONAL},
			"09": {Mask: rules.MASK_OPTIONAL},
		},
	},
	1: rules.SegmentRule{
		Name:        "N3",
		Description: "OTHER SUBSCRIBER ADDRESS - 2330A",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"02": {Mask: rules.MASK_OPTIONAL},
		},
	},
	2: rules.SegmentRule{
		Name:        "N4",
		Description: "OTHER SUBSCRIBER CITY, STATE, ZIP CODE - 2330A",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"02": {Mask: rules.MASK_OPTIONAL},
			"03": {Mask: rules.MASK_OPTIONAL},
		},
	},
	3: rules.SegmentRule{
		Name:        "REF",
		Description: "OTHER SUBSCRIBER SECONDARY IDENTIFICATION - 2330A",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"SY"}},
		},
	},
}

var L2330BRule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "NM1",
		Description: "OTHER PAYER NAME - 2330B",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"PR"}},
			"02": {AcceptValues: []string{"2"}},
			"04": {Mask: rules.MASK_NOTUSED},
			"05": {Mask: rules.MASK_NOTUSED},
			"06": {Mask: rules.MASK_NOTUSED},
			"07": {Mask: rules.MASK_NOTUSED},
			"08": {Mask: rules.MASK_OPTIONAL},
			"09": {Mask: rules.MASK_OPTIONAL},
		},
	},
	1: rules.SegmentRule{
		Name:        "N3",
		Description: "OTHER PAYER ADDRESS - 2330B",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"02": {Mask: rules.MASK_OPTIONAL},
		},
	},
	2: rules.SegmentRule{
		Name:        "N4",
		Description: "OTHER PAYER CITY, STATE, ZIP CODE - 2330B",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"02": {Mask: rules.MASK_OPTIONAL},
			"03": {Mask: rules.MASK_OPTIONAL},
		},
	},
	3: rules.SegmentRule{
		Name:        "DTP",
		Description: "CLAIM CHECK OR REMITTANCE DATE - 2330B",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"573"}},
			"02": {AcceptValues: []string{"D8"}},
		},
	},
	// One entry for the five REF segments the reference lists at this position, in any order:
	//   Other Payer Secondary Identifier (REF01 2U, EI, FY, NF): optional, max 2
	//   Other Payer Prior Authorization Number (REF01 G1): optional, max 1
	//   Other Payer Referral Number (REF01 9F): optional, max 1
	//   Other Payer Claim Adjustment Indicator (REF01 T4; REF02 Y): optional, max 1
	//   Other Payer Claim Control Number (REF01 F8): optional, max 1
	4: rules.SegmentRule{
		Name:        "REF",
		Description: "OTHER PAYER REFERENCE IDENTIFICATION - 2330B",
		RepeatCount: 6,
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"2U", "EI", "FY", "NF", "G1", "9F", "T4", "F8"}},
		},
	},
}

var L2330CRule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "NM1",
		Description: "OTHER PAYER REFERRING PROVIDER - 2330C",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"DN", "P3"}},
			"02": {AcceptValues: []string{"1"}},
			"03": {Mask: rules.MASK_NOTUSED},
			"04": {Mask: rules.MASK_NOTUSED},
			"05": {Mask: rules.MASK_NOTUSED},
			"06": {Mask: rules.MASK_NOTUSED},
			"07": {Mask: rules.MASK_NOTUSED},
			"08": {Mask: rules.MASK_OPTIONAL},
			"09": {Mask: rules.MASK_OPTIONAL},
		},
	},
	1: rules.SegmentRule{
		Name:        "REF",
		Description: "OTHER PAYER REFERRING PROVIDER SECONDARY IDENTIFICATION - 2330C",
		Mask:        rules.MASK_REQUIRED,
		RepeatCount: 3,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"0B", "1G", "G2"}},
		},
	},
}

var L2330DRule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "NM1",
		Description: "OTHER PAYER RENDERING PROVIDER - 2330D",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"82"}},
			"02": {AcceptValues: []string{"1", "2"}},
			"03": {Mask: rules.MASK_NOTUSED},
			"04": {Mask: rules.MASK_NOTUSED},
			"05": {Mask: rules.MASK_NOTUSED},
			"06": {Mask: rules.MASK_NOTUSED},
			"07": {Mask: rules.MASK_NOTUSED},
			"08": {Mask: rules.MASK_OPTIONAL},
			"09": {Mask: rules.MASK_OPTIONAL},
		},
	},
	1: rules.SegmentRule{
		Name:        "REF",
		Description: "OTHER PAYER RENDERING PROVIDER SECONDARY IDENTIFICATION - 2330D",
		Mask:        rules.MASK_REQUIRED,
		RepeatCount: 3,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"0B", "1G", "G2", "LU"}},
		},
	},
}

var L2330ERule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "NM1",
		Description: "OTHER PAYER SERVICE FACILITY LOCATION - 2330E",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"77"}},
			"02": {AcceptValues: []string{"2"}},
			"03": {Mask: rules.MASK_NOTUSED},
			"04": {Mask: rules.MASK_NOTUSED},
			"05": {Mask: rules.MASK_NOTUSED},
			"06": {Mask: rules.MASK_NOTUSED},
			"07": {Mask: rules.MASK_NOTUSED},
			"08": {Mask: rules.MASK_OPTIONAL},
			"09": {Mask: rules.MASK_OPTIONAL},
		},
	},
	1: rules.SegmentRule{
		Name:        "REF",
		Description: "OTHER PAYER SERVICE FACILITY LOCATION SECONDARY IDENTIFICATION - 2330E",
		Mask:        rules.MASK_REQUIRED,
		RepeatCount: 3,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"0B", "G2", "LU"}},
		},
	},
}

var L2330FRule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "NM1",
		Description: "OTHER PAYER SUPERVISING PROVIDER - 2330F",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"DQ"}},
			"02": {AcceptValues: []string{"1"}},
			"03": {Mask: rules.MASK_NOTUSED},
			"04": {Mask: rules.MASK_NOTUSED},
			"05": {Mask: rules.MASK_NOTUSED},
			"06": {Mask: rules.MASK_NOTUSED},
			"07": {Mask: rules.MASK_NOTUSED},
			"08": {Mask: rules.MASK_OPTIONAL},
			"09": {Mask: rules.MASK_OPTIONAL},
		},
	},
	1: rules.SegmentRule{
		Name:        "REF",
		Description: "OTHER PAYER SUPERVISING PROVIDER SECONDARY IDENTIFICATION - 2330F",
		Mask:        rules.MASK_REQUIRED,
		RepeatCount: 3,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"0B", "1G", "G2", "LU"}},
		},
	},
}

var L2330GRule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "NM1",
		Description: "OTHER PAYER BILLING PROVIDER - 2330G",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"85"}},
			"02": {AcceptValues: []string{"1", "2"}},
			"03": {Mask: rules.MASK_NOTUSED},
			"04": {Mask: rules.MASK_NOTUSED},
			"05": {Mask: rules.MASK_NOTUSED},
			"06": {Mask: rules.MASK_NOTUSED},
			"07": {Mask: rules.MASK_NOTUSED},
			"08": {Mask: rules.MASK_OPTIONAL},
			"09": {Mask: rules.MASK_OPTIONAL},
		},
	},
	1: rules.SegmentRule{
		Name:        "REF",
		Description: "OTHER PAYER BILLING PROVIDER SECONDARY IDENTIFICATION - 2330G",
		Mask:        rules.MASK_REQUIRED,
		RepeatCount: 2,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"G2", "LU"}},
		},
	},
}

var L2400Rule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "LX",
		Description: "SERVICE LINE NUMBER - 2400",
		Mask:        rules.MASK_REQUIRED,
		Elements:    rules.ElementSetRule{},
	},
	1: rules.SegmentRule{
		Name:        "SV1",
		Description: "PROFESSIONAL SERVICE - 2400",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED},
			"02": {Mask: rules.MASK_REQUIRED},
			"03": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"MJ", "UN"}},
			"04": {Mask: rules.MASK_REQUIRED},
			"05": {Mask: rules.MASK_OPTIONAL},
			"06": {Mask: rules.MASK_NOTUSED},
			"07": {Mask: rules.MASK_REQUIRED},
			"08": {Mask: rules.MASK_NOTUSED},
			"09": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"Y"}},
			"10": {Mask: rules.MASK_NOTUSED},
			"11": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"Y"}},
			"12": {Mask: rules.MASK_OPTIONAL},
			"13": {Mask: rules.MASK_NOTUSED},
			"14": {Mask: rules.MASK_NOTUSED},
			"15": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"0"}},
			"16": {Mask: rules.MASK_NOTUSED},
			"17": {Mask: rules.MASK_NOTUSED},
			"18": {Mask: rules.MASK_NOTUSED},
			"19": {Mask: rules.MASK_NOTUSED},
			"20": {Mask: rules.MASK_NOTUSED},
			"21": {Mask: rules.MASK_NOTUSED},
		},
	},
	2: rules.SegmentRule{
		Name:        "SV5",
		Description: "DURABLE MEDICAL EQUIPMENT SERVICE - 2400",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED},
			"02": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"DA"}},
			"03": {Mask: rules.MASK_REQUIRED},
			"04": {Mask: rules.MASK_REQUIRED},
			"05": {Mask: rules.MASK_REQUIRED},
			"06": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"1", "4", "6"}},
			"07": {Mask: rules.MASK_NOTUSED},
		},
	},
	// One entry for the two PWK segments the reference lists at this position, in any order:
	//   Line Supplemental Information (PWK02 AA, BM, EL, FT): optional, max 10
	//   Durable Medical Equipment Certificate of Medical Necessity Indicator (PWK01 CT; PWK02 AB, AD, AF, AG, NS): optional, max 1
	3: rules.SegmentRule{
		Name:        "PWK",
		Description: "LINE SUPPLEMENTAL INFORMATION / DURABLE MEDICAL EQUIPMENT CERTIFICATE OF MEDICAL NECESSITY INDICATOR - 2400",
		RepeatCount: 11,
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"03", "04", "05", "06", "07", "08", "09", "10", "11", "13", "15", "21", "A3", "A4", "AM", "AS", "B2", "B3", "B4", "BR", "BS", "BT", "CB", "CK", "CT", "D2", "DA", "DB", "DG", "DJ", "DS", "EB", "HC", "HR", "I5", "IR", "LA", "M1", "MT", "NN", "OB", "OC", "OD", "OE", "OX", "OZ", "P4", "P5", "PE", "PN", "PO", "PQ", "PY", "PZ", "RB", "RR", "RT", "RX", "SG", "V5", "XP"}},
			"02": {AcceptValues: []string{"AA", "BM", "EL", "FT", "AB", "AD", "AF", "AG", "NS"}},
			"03": {Mask: rules.MASK_NOTUSED},
			"04": {Mask: rules.MASK_NOTUSED},
			"05": {Mask: rules.MASK_OPTIONAL},
			"06": {Mask: rules.MASK_OPTIONAL},
		},
	},
	4: rules.SegmentRule{
		Name:        "CR1",
		Description: "AMBULANCE TRANSPORT INFORMATION - 2400",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"LB"}},
			"02": {Mask: rules.MASK_OPTIONAL},
			"03": {Mask: rules.MASK_NOTUSED},
			"04": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"A", "B", "C", "D", "E"}},
			"05": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"DH"}},
			"06": {Mask: rules.MASK_REQUIRED},
			"07": {Mask: rules.MASK_NOTUSED},
			"08": {Mask: rules.MASK_NOTUSED},
			"09": {Mask: rules.MASK_OPTIONAL},
			"10": {Mask: rules.MASK_OPTIONAL},
		},
	},
	5: rules.SegmentRule{
		Name:        "CR3",
		Description: "DURABLE MEDICAL EQUIPMENT CERTIFICATION - 2400",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"I", "R", "S"}},
			"02": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"MO"}},
			"03": {Mask: rules.MASK_REQUIRED},
			"04": {Mask: rules.MASK_OPTIONAL},
			"05": {Mask: rules.MASK_OPTIONAL},
		},
	},
	// The reference lists the three CRC segments at one position. They keep an entry each, in the order
	// of the reference, because their codes differ by kind: another order is not accepted.
	6: rules.SegmentRule{
		Name:        "CRC",
		Description: "AMBULANCE CERTIFICATION - 2400",
		RepeatCount: 3,
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"07"}},
			"02": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"N", "Y"}},
			"03": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"01", "04", "05", "06", "07", "08", "09", "12"}},
			"04": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"01", "04", "05", "06", "07", "08", "09", "12"}},
			"05": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"01", "04", "05", "06", "07", "08", "09", "12"}},
			"06": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"01", "04", "05", "06", "07", "08", "09", "12"}},
			"07": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"01", "04", "05", "06", "07", "08", "09", "12"}},
		},
	},
	7: rules.SegmentRule{
		Name:        "CRC",
		Description: "HOSPICE EMPLOYEE INDICATOR - 2400",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"70"}},
			"02": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"N", "Y"}},
			"03": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"65"}},
			"04": {Mask: rules.MASK_NOTUSED},
			"05": {Mask: rules.MASK_NOTUSED},
			"06": {Mask: rules.MASK_NOTUSED},
			"07": {Mask: rules.MASK_NOTUSED},
		},
	},
	8: rules.SegmentRule{
		Name:        "CRC",
		Description: "CONDITION INDICATOR/DURABLE MEDICAL EQUIPMENT - 2400",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"09"}},
			"02": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"N", "Y"}},
			"03": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"38", "ZV"}},
			"04": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"38", "ZV"}},
			"05": {Mask: rules.MASK_NOTUSED},
			"06": {Mask: rules.MASK_NOTUSED},
			"07": {Mask: rules.MASK_NOTUSED},
		},
	},
	// The reference lists ten DTP segments at this position. The service date is mandatory, so it keeps
	// its own entry and comes first; the other nine share one entry and come in any order.
	9: rules.SegmentRule{
		Name:        "DTP",
		Description: "DATE - SERVICE DATE - 2400",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"472"}},
			"02": {AcceptValues: []string{"D8", "RD8"}},
		},
	},
	// One entry for nine DTP segments (all optional; 8 with max 1 and one with max 2, so 10 in all):
	//   Date - Prescription Date (DTP01 471): max 1
	//   DATE - Certification Revision/Recertification Date (DTP01 607): max 1
	//   Date - Begin Therapy Date (DTP01 463): max 1
	//   Date - Last Certification Date (DTP01 461): max 1
	//   Date - Last Seen Date (DTP01 304): max 1
	//   Date - Test Date (DTP01 738, 739): max 2
	//   Date - Shipped Date (DTP01 011): max 1
	//   Date - Last X-ray Date (DTP01 455): max 1
	//   Date - Initial Treatment Date (DTP01 454): max 1
	10: rules.SegmentRule{
		Name:        "DTP",
		Description: "LINE DATES - 2400",
		RepeatCount: 10,
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"471", "607", "463", "461", "304", "738", "739", "011", "455", "454"}},
			"02": {AcceptValues: []string{"D8"}},
		},
	},
	// One entry for the two QTY segments the reference lists at this position, in any order:
	//   Ambulance Patient Count (QTY01 PT): optional, max 1
	//   Obstetric Anesthesia Additional Units (QTY01 FL): optional, max 1
	// The reference has MEA (Test Result, optional, max 5) after QTY: this library has no MEA segment.
	11: rules.SegmentRule{
		Name:        "QTY",
		Description: "AMBULANCE PATIENT COUNT, OBSTETRIC ANESTHESIA ADDITIONAL UNITS - 2400",
		RepeatCount: 2,
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"PT", "FL"}},
			"02": {Mask: rules.MASK_REQUIRED},
			"03": {Mask: rules.MASK_NOTUSED},
			"04": {Mask: rules.MASK_NOTUSED},
		},
	},
	12: rules.SegmentRule{
		Name:        "CN1",
		Description: "CONTRACT INFORMATION - 2400",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"01", "02", "03", "04", "05", "06", "09"}},
			"02": {Mask: rules.MASK_OPTIONAL},
			"03": {Mask: rules.MASK_OPTIONAL},
			"04": {Mask: rules.MASK_OPTIONAL},
			"05": {Mask: rules.MASK_OPTIONAL},
			"06": {Mask: rules.MASK_OPTIONAL},
		},
	},
	// One entry for the nine REF segments the reference lists at this position, in any order
	// (all optional; 7 with max 1 and two with max 5, so 17 in all):
	//   Repriced Line Item Reference Number (REF01 9B): max 1
	//   Adjusted Repriced Line Item Reference Number (REF01 9D): max 1
	//   Prior Authorization (REF01 G1): max 5
	//   Line Item Control Number (REF01 6R): max 1
	//   Mammography Certification Number (REF01 EW): max 1
	//   Clinical Laboratory Improvement Amendment (CLIA) Number (REF01 X4): max 1
	//   Referring Clinical Laboratory Improvement Amendment (CLIA) Facility Identification (REF01 F4): max 1
	//   Immunization Batch Number (REF01 BT): max 1
	//   Referral Number (REF01 9F): max 5
	13: rules.SegmentRule{
		Name:        "REF",
		Description: "LINE ITEM REFERENCE IDENTIFICATION - 2400",
		RepeatCount: 17,
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"9B", "9D", "G1", "6R", "EW", "X4", "F4", "BT", "9F"}},
			"02": {Mask: rules.MASK_REQUIRED},
			"03": {Mask: rules.MASK_NOTUSED},
		},
	},
	// One entry for the two AMT segments the reference lists at this position, in any order:
	//   Sales Tax Amount (AMT01 T): optional, max 1
	//   Postage Claimed Amount (AMT01 F4): optional, max 1
	// The reference has K3 (File Information, optional, max 10) after AMT: this library has no K3 segment.
	14: rules.SegmentRule{
		Name:        "AMT",
		Description: "SALES TAX AMOUNT, POSTAGE CLAIMED AMOUNT - 2400",
		RepeatCount: 2,
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"T", "F4"}},
			"02": {Mask: rules.MASK_REQUIRED},
			"03": {Mask: rules.MASK_NOTUSED},
		},
	},
	// One entry for the two NTE segments the reference lists at this position, in any order:
	//   Line Note (NTE01 ADD, DCP): optional, max 1
	//   Third Party Organization Notes (NTE01 TPO): optional, max 1
	// The reference has PS1 (Purchased Service Information, optional, max 1) after NTE: this library has no PS1 segment.
	15: rules.SegmentRule{
		Name:        "NTE",
		Description: "LINE NOTE, THIRD PARTY ORGANIZATION NOTES - 2400",
		RepeatCount: 2,
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"ADD", "DCP", "TPO"}},
			"02": {Mask: rules.MASK_REQUIRED},
		},
	},
	16: rules.SegmentRule{
		Name:        "HCP",
		Description: "LINE PRICING/REPRICING INFORMATION - 2400",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"00", "01", "02", "03", "04", "05", "07", "08", "09", "10", "11", "12", "13", "14"}},
			"02": {Mask: rules.MASK_REQUIRED},
			"03": {Mask: rules.MASK_OPTIONAL},
			"04": {Mask: rules.MASK_OPTIONAL},
			"05": {Mask: rules.MASK_OPTIONAL},
			"06": {Mask: rules.MASK_OPTIONAL},
			"07": {Mask: rules.MASK_OPTIONAL},
			"08": {Mask: rules.MASK_NOTUSED},
			"09": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"ER", "HC", "IV", "WK"}},
			"10": {Mask: rules.MASK_OPTIONAL},
			"11": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"MJ", "UN"}},
			"12": {Mask: rules.MASK_OPTIONAL},
			"13": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"T1", "T2", "T3", "T4", "T5", "T6"}},
			"14": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"1", "2", "3", "4", "5"}},
			"15": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"1", "2", "3", "4", "5", "6"}},
		},
	},
}

// This library has no LIN segment, so loop 2410 is never matched: a line with a drug identification is rejected.
var L2410Rule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "LIN",
		Description: "DRUG IDENTIFICATION - 2410",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_OPTIONAL},
			"02": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"N4", "EN", "EO", "HI", "ON", "UK", "UP"}},
			"03": {Mask: rules.MASK_OPTIONAL},
		},
	},
	1: rules.SegmentRule{
		Name:        "CTP",
		Description: "DRUG QUANTITY - 2410",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_OPTIONAL},
			"02": {Mask: rules.MASK_OPTIONAL},
			"03": {Mask: rules.MASK_OPTIONAL},
			"04": {Mask: rules.MASK_OPTIONAL},
			"05": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"01": {Mask: rules.MASK_OPTIONAL},
					"02": {Mask: rules.MASK_OPTIONAL},
					"03": {Mask: rules.MASK_OPTIONAL},
					"04": {Mask: rules.MASK_OPTIONAL},
					"05": {Mask: rules.MASK_OPTIONAL},
					"06": {Mask: rules.MASK_OPTIONAL},
				}},
		},
	},
	2: rules.SegmentRule{
		Name:        "REF",
		Description: "PRESCRIPTION OR COMPOUND DRUG ASSOCIATION NUMBER - 2410",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"VV", "XZ"}},
			"02": {Mask: rules.MASK_REQUIRED},
		},
	},
}

var L2420ARule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "NM1",
		Description: "RENDERING PROVIDER NAME - 2420A",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"82"}},
			"02": {AcceptValues: []string{"1", "2"}},
			"03": {Mask: rules.MASK_OPTIONAL},
			"04": {Mask: rules.MASK_OPTIONAL},
			"05": {Mask: rules.MASK_NOTUSED},
			"06": {Mask: rules.MASK_OPTIONAL},
			"07": {Mask: rules.MASK_OPTIONAL},
			"08": {Mask: rules.MASK_OPTIONAL},
			"09": {Mask: rules.MASK_OPTIONAL},
		},
	},
	1: rules.SegmentRule{
		Name:        "PRV",
		Description: "RENDERING PROVIDER SPECIALTY INFORMATION - 2420A",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"PE"}},
			"02": {AcceptValues: []string{"PXC"}},
		},
	},
	2: rules.SegmentRule{
		Name:        "REF",
		Description: "RENDERING PROVIDER SECONDARY IDENTIFICATION - 2420A",
		Mask:        rules.MASK_OPTIONAL,
		RepeatCount: 20,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"0B", "1G", "G2", "LU"}},
		},
	},
}

var L2420BRule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "NM1",
		Description: "PURCHASED SERVICE PROVIDER NAME - 2420B",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"QB"}},
			"02": {AcceptValues: []string{"1", "2"}},
			"03": {Mask: rules.MASK_NOTUSED},
			"04": {Mask: rules.MASK_NOTUSED},
			"05": {Mask: rules.MASK_NOTUSED},
			"06": {Mask: rules.MASK_NOTUSED},
			"07": {Mask: rules.MASK_NOTUSED},
			"08": {Mask: rules.MASK_OPTIONAL},
			"09": {Mask: rules.MASK_OPTIONAL},
		},
	},
	1: rules.SegmentRule{
		Name:        "REF",
		Description: "PURCHASED SERVICE PROVIDER SECONDARY IDENTIFICATION - 2420B",
		Mask:        rules.MASK_OPTIONAL,
		RepeatCount: 20,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"0B", "1G", "G2"}},
		},
	},
}

var L2420CRule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "NM1",
		Description: "SERVICE FACILITY LOCATION NAME - 2420C",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"77"}},
			"02": {AcceptValues: []string{"2"}},
			"03": {Mask: rules.MASK_NOTUSED},
			"04": {Mask: rules.MASK_NOTUSED},
			"05": {Mask: rules.MASK_NOTUSED},
			"06": {Mask: rules.MASK_NOTUSED},
			"07": {Mask: rules.MASK_NOTUSED},
			"08": {Mask: rules.MASK_OPTIONAL},
			"09": {Mask: rules.MASK_OPTIONAL},
		},
	},
	1: rules.SegmentRule{
		Name:        "N3",
		Description: "SERVICE FACILITY LOCATION ADDRESS - 2420C",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"02": {Mask: rules.MASK_OPTIONAL},
		},
	},
	2: rules.SegmentRule{
		Name:        "N4",
		Description: "SERVICE FACILITY LOCATION CITY, STATE, ZIP CODE - 2420C",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"02": {Mask: rules.MASK_OPTIONAL},
			"03": {Mask: rules.MASK_OPTIONAL},
		},
	},
	3: rules.SegmentRule{
		Name:        "REF",
		Description: "SERVICE FACILITY LOCATION SECONDARY IDENTIFICATION - 2420C",
		Mask:        rules.MASK_OPTIONAL,
		RepeatCount: 3,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"G2", "LU"}},
		},
	},
}

var L2420DRule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "NM1",
		Description: "SUPERVISING PROVIDER NAME - 2420D",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"DQ"}},
			"02": {AcceptValues: []string{"1"}},
			"03": {Mask: rules.MASK_NOTUSED},
			"04": {Mask: rules.MASK_NOTUSED},
			"05": {Mask: rules.MASK_NOTUSED},
			"06": {Mask: rules.MASK_NOTUSED},
			"07": {Mask: rules.MASK_NOTUSED},
			"08": {Mask: rules.MASK_OPTIONAL},
			"09": {Mask: rules.MASK_OPTIONAL},
		},
	},
	1: rules.SegmentRule{
		Name:        "REF",
		Description: "SUPERVISING PROVIDER SECONDARY IDENTIFICATION - 2420D",
		Mask:        rules.MASK_OPTIONAL,
		RepeatCount: 20,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"0B", "1G", "G2", "LU"}},
		},
	},
}

var L2420ERule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "NM1",
		Description: "ORDERING PROVIDER NAME - 2420E",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"DK"}},
			"02": {AcceptValues: []string{"1"}},
			"03": {Mask: rules.MASK_NOTUSED},
			"04": {Mask: rules.MASK_NOTUSED},
			"05": {Mask: rules.MASK_NOTUSED},
			"06": {Mask: rules.MASK_NOTUSED},
			"07": {Mask: rules.MASK_NOTUSED},
			"08": {Mask: rules.MASK_OPTIONAL},
			"09": {Mask: rules.MASK_OPTIONAL},
		},
	},
	1: rules.SegmentRule{
		Name:        "N3",
		Description: "ORDERING PROVIDER ADDRESS - 2420E",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"02": {Mask: rules.MASK_OPTIONAL},
		},
	},
	2: rules.SegmentRule{
		Name:        "N4",
		Description: "ORDERING PROVIDER CITY, STATE, ZIP CODE - 2420E",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"02": {Mask: rules.MASK_OPTIONAL},
			"03": {Mask: rules.MASK_OPTIONAL},
		},
	},
	3: rules.SegmentRule{
		Name:        "REF",
		Description: "ORDERING PROVIDER SECONDARY IDENTIFICATION - 2420E",
		Mask:        rules.MASK_OPTIONAL,
		RepeatCount: 20,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"0B", "1G", "G2"}},
		},
	},
	4: rules.SegmentRule{
		Name:        "PER",
		Description: "ORDERING PROVIDER CONTACT INFORMATION - 2420E",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"IC"}},
			"02": {Mask: rules.MASK_OPTIONAL},
			"03": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"EM", "FX", "TE"}},
			"04": {Mask: rules.MASK_REQUIRED},
			"05": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"EX", "EM", "FX", "TE"}},
			"06": {Mask: rules.MASK_OPTIONAL},
			"07": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"EX", "EM", "FX", "TE"}},
			"08": {Mask: rules.MASK_OPTIONAL},
		},
	},
}

var L2420FRule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "NM1",
		Description: "REFERRING PROVIDER NAME - 2420F",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"DN", "P3"}},
			"02": {AcceptValues: []string{"1"}},
			"03": {Mask: rules.MASK_NOTUSED},
			"04": {Mask: rules.MASK_NOTUSED},
			"05": {Mask: rules.MASK_NOTUSED},
			"06": {Mask: rules.MASK_NOTUSED},
			"07": {Mask: rules.MASK_NOTUSED},
			"08": {Mask: rules.MASK_OPTIONAL},
			"09": {Mask: rules.MASK_OPTIONAL},
		},
	},
	1: rules.SegmentRule{
		Name:        "REF",
		Description: "REFERRING PROVIDER SECONDARY IDENTIFICATION - 2420F",
		Mask:        rules.MASK_OPTIONAL,
		RepeatCount: 20,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"0B", "1G", "G2"}},
		},
	},
}

var L2420GRule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "NM1",
		Description: "AMBULANCE PICK-UP LOCATION - 2420G",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"PW"}},
			"02": {AcceptValues: []string{"2"}},
			"03": {Mask: rules.MASK_NOTUSED},
			"04": {Mask: rules.MASK_NOTUSED},
			"05": {Mask: rules.MASK_NOTUSED},
			"06": {Mask: rules.MASK_NOTUSED},
			"07": {Mask: rules.MASK_NOTUSED},
			"08": {Mask: rules.MASK_NOTUSED},
			"09": {Mask: rules.MASK_NOTUSED},
		},
	},
	1: rules.SegmentRule{
		Name:        "N3",
		Description: "AMBULANCE PICK-UP LOCATION ADDRESS - 2420G",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"02": {Mask: rules.MASK_OPTIONAL},
		},
	},
	2: rules.SegmentRule{
		Name:        "N4",
		Description: "AMBULANCE PICK-UP LOCATION CITY, STATE, ZIP CODE - 2420G",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"02": {Mask: rules.MASK_OPTIONAL},
			"03": {Mask: rules.MASK_OPTIONAL},
		},
	},
}

var L2420HRule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "NM1",
		Description: "AMBULANCE DROP-OFF LOCATION - 2420H",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"45"}},
			"02": {AcceptValues: []string{"2"}},
			"03": {Mask: rules.MASK_NOTUSED},
			"04": {Mask: rules.MASK_NOTUSED},
			"05": {Mask: rules.MASK_NOTUSED},
			"06": {Mask: rules.MASK_NOTUSED},
			"07": {Mask: rules.MASK_NOTUSED},
			"08": {Mask: rules.MASK_NOTUSED},
			"09": {Mask: rules.MASK_NOTUSED},
		},
	},
	1: rules.SegmentRule{
		Name:        "N3",
		Description: "AMBULANCE DROP-OFF LOCATION ADDRESS - 2420H",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"02": {Mask: rules.MASK_OPTIONAL},
		},
	},
	2: rules.SegmentRule{
		Name:        "N4",
		Description: "AMBULANCE DROP-OFF LOCATION CITY, STATE, ZIP CODE - 2420H",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"02": {Mask: rules.MASK_OPTIONAL},
			"03": {Mask: rules.MASK_OPTIONAL},
		},
	},
}

var L2430Rule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "SVD",
		Description: "LINE ADJUDICATION INFORMATION - 2430",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_OPTIONAL},
			"02": {Mask: rules.MASK_OPTIONAL},
			"03": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"01": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"ER", "HC", "IV", "WK"}},
					"02": {Mask: rules.MASK_OPTIONAL},
					"03": {Mask: rules.MASK_OPTIONAL},
					"04": {Mask: rules.MASK_OPTIONAL},
					"05": {Mask: rules.MASK_OPTIONAL},
					"06": {Mask: rules.MASK_OPTIONAL},
					"07": {Mask: rules.MASK_OPTIONAL},
				},
			},
			"04": {Mask: rules.MASK_OPTIONAL},
			"05": {Mask: rules.MASK_OPTIONAL},
			"06": {Mask: rules.MASK_OPTIONAL},
		},
	},
	1: rules.SegmentRule{
		Name:        "CAS",
		Description: "LINE ADJUSTMENT - 2430",
		RepeatCount: 5,
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"CO", "CR", "OA", "PI", "PR"}},
		},
	},
	2: rules.SegmentRule{
		Name:        "DTP",
		Description: "LINE CHECK OR REMITTANCE DATE - 2430",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"573"}},
			"02": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"D8"}},
			"03": {Mask: rules.MASK_REQUIRED},
		},
	},
	3: rules.SegmentRule{
		Name:        "AMT",
		Description: "REMAINING PATIENT LIABILITY - 2430",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"EAF"}},
			"02": {Mask: rules.MASK_OPTIONAL},
			"03": {Mask: rules.MASK_OPTIONAL},
		},
	},
}

// The reference has FRM (Supporting Documentation, mandatory, max 99) after LQ: this library has no FRM segment,
// so a form with its documentation is rejected.
var L2440Rule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "LQ",
		Description: "FORM IDENTIFICATION CODE - 2440",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"AS", "UT"}},
		},
	},
}

var L2000CRule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "HL",
		Description: "PATIENT HIERARCHICAL LEVEL - 2000C",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"02": {Mask: rules.MASK_REQUIRED},
			"03": {AcceptValues: []string{"23"}},
			"04": {AcceptValues: []string{"0"}},
		},
	},
	1: rules.SegmentRule{
		Name:        "PAT",
		Description: "PATIENT INFORMATION - 2000C",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"01", "19", "20", "21", "39", "40", "53", "G8"}},
			"02": {Mask: rules.MASK_NOTUSED},
			"03": {Mask: rules.MASK_NOTUSED},
			"04": {Mask: rules.MASK_NOTUSED},
			"05": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"D8"}},
			"06": {Mask: rules.MASK_OPTIONAL},
			"07": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"01"}},
			"08": {Mask: rules.MASK_OPTIONAL},
			"09": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"Y"}},
		},
	},
}

var L2010CARule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "NM1",
		Description: "PATIENT NAME - 2010CA",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"QC"}},
			"02": {AcceptValues: []string{"1"}},
			"04": {Mask: rules.MASK_OPTIONAL},
			"05": {Mask: rules.MASK_OPTIONAL},
			"06": {Mask: rules.MASK_NOTUSED},
			"07": {Mask: rules.MASK_OPTIONAL},
			"08": {Mask: rules.MASK_NOTUSED},
			"09": {Mask: rules.MASK_NOTUSED},
		},
	},
	1: rules.SegmentRule{
		Name:        "N3",
		Description: "PATIENT ADDRESS - 2010CA",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"02": {Mask: rules.MASK_OPTIONAL},
		},
	},
	2: rules.SegmentRule{
		Name:        "N4",
		Description: "PATIENT CITY, STATE, ZIP CODE - 2010CA",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"02": {Mask: rules.MASK_OPTIONAL},
			"03": {Mask: rules.MASK_OPTIONAL},
		},
	},
	3: rules.SegmentRule{
		Name:        "DMG",
		Description: "PATIENT DEMOGRAPHIC INFORMATION - 2010CA",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"D8"}},
			"03": {AcceptValues: []string{"F", "M", "U"}},
		},
	},
	// One entry for the two REF segments the reference lists at this position, in any order:
	//   Property and Casualty Claim Number (REF01 Y4): optional, max 1
	//   Property and Casualty Patient Identifier (REF01 1W, SY): optional, max 1
	4: rules.SegmentRule{
		Name:        "REF",
		Description: "PROPERTY AND CASUALTY CLAIM NUMBER / PROPERTY AND CASUALTY PATIENT IDENTIFIER - 2010CA",
		RepeatCount: 2,
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"Y4", "1W", "SY"}},
		},
	},
	5: rules.SegmentRule{
		Name:        "PER",
		Description: "PROPERTY AND CASUALTY PATIENT CONTACT INFORMATION - 2010CA",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"IC"}},
			"02": {Mask: rules.MASK_OPTIONAL},
			"03": {AcceptValues: []string{"TE"}},
			"05": {AcceptValues: []string{"EX"}, Mask: rules.MASK_OPTIONAL},
			"06": {Mask: rules.MASK_OPTIONAL},
			"07": {Mask: rules.MASK_NOTUSED},
			"08": {Mask: rules.MASK_NOTUSED},
		},
	},
}

var L2300Composite = rules.LoopSetRule{
	0: {
		Segments:    L2310ARule,
		Mask:        rules.MASK_OPTIONAL,
		RepeatCount: 2,
		Name:        "2310A",
	},
	1: {
		Segments: L2310BRule,
		Mask:     rules.MASK_OPTIONAL,
		Name:     "2310B",
	},
	2: {
		Segments: L2310CRule,
		Mask:     rules.MASK_OPTIONAL,
		Name:     "2310C",
	},
	3: {
		Segments: L2310DRule,
		Mask:     rules.MASK_OPTIONAL,
		Name:     "2310D",
	},
	4: {
		Segments: L2310ERule,
		Mask:     rules.MASK_OPTIONAL,
		Name:     "2310E",
	},
	5: {
		Segments: L2310FRule,
		Mask:     rules.MASK_OPTIONAL,
		Name:     "2310F",
	},
	6: {
		Segments:    L2320Rule,
		Mask:        rules.MASK_OPTIONAL,
		RepeatCount: 10,
		Name:        "2320",
		Composite: rules.LoopSetRule{
			0: {
				Segments: L2330ARule,
				Mask:     rules.MASK_REQUIRED,
				Name:     "2330A",
			},
			1: {
				Segments: L2330BRule,
				Mask:     rules.MASK_REQUIRED,
				Name:     "2330B",
			},
			2: {
				Segments:    L2330CRule,
				Mask:        rules.MASK_OPTIONAL,
				RepeatCount: 2,
				Name:        "2330C",
			},
			3: {
				Segments: L2330DRule,
				Mask:     rules.MASK_OPTIONAL,
				Name:     "2330D",
			},
			4: {
				Segments: L2330ERule,
				Mask:     rules.MASK_OPTIONAL,
				Name:     "2330E",
			},
			5: {
				Segments: L2330FRule,
				Mask:     rules.MASK_OPTIONAL,
				Name:     "2330F",
			},
			6: {
				Segments: L2330GRule,
				Mask:     rules.MASK_OPTIONAL,
				Name:     "2330G",
			},
		},
	},
	7: {
		Segments:    L2400Rule,
		Mask:        rules.MASK_REQUIRED,
		RepeatCount: 50,
		Name:        "2400",
		Composite: rules.LoopSetRule{
			0: {
				Segments: L2410Rule,
				Mask:     rules.MASK_OPTIONAL,
				Name:     "2410",
			},
			1: {
				Segments: L2420ARule,
				Mask:     rules.MASK_OPTIONAL,
				Name:     "2420A",
			},
			2: {
				Segments: L2420BRule,
				Mask:     rules.MASK_OPTIONAL,
				Name:     "2420B",
			},
			3: {
				Segments: L2420CRule,
				Mask:     rules.MASK_OPTIONAL,
				Name:     "2420C",
			},
			4: {
				Segments: L2420DRule,
				Mask:     rules.MASK_OPTIONAL,
				Name:     "2420D",
			},
			5: {
				Segments: L2420ERule,
				Mask:     rules.MASK_OPTIONAL,
				Name:     "2420E",
			},
			6: {
				Segments:    L2420FRule,
				Mask:        rules.MASK_OPTIONAL,
				RepeatCount: 2,
				Name:        "2420F",
			},
			7: {
				Segments: L2420GRule,
				Mask:     rules.MASK_OPTIONAL,
				Name:     "2420G",
			},
			8: {
				Segments: L2420HRule,
				Mask:     rules.MASK_OPTIONAL,
				Name:     "2420H",
			},
			9: {
				Segments:    L2430Rule,
				Mask:        rules.MASK_OPTIONAL,
				RepeatCount: 15,
				Name:        "2430",
			},
			10: {
				Segments:    L2440Rule,
				Mask:        rules.MASK_OPTIONAL,
				RepeatCount: rules.GREATER_THAN_ONE,
				Name:        "2440",
			},
		},
	},
}

var TransactionSetRule = rules.TransactionRule{
	ST: rules.SegmentRule{
		Name:        "ST",
		Description: "TRANSACTION SET HEADER",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"837"}},
			"02": {Mask: rules.MASK_REQUIRED},
			"03": {AcceptValues: []string{"005010X222A1", "005010X222A2"}, Mask: rules.MASK_REQUIRED},
		},
	},
	Composite: rules.LoopRule{
		Name: "Transaction Loop",
		Mask: rules.MASK_REQUIRED,
		Segments: rules.SegmentSetRule{
			0: rules.SegmentRule{
				Name:        "BHT",
				Description: "BEGINNING OF HIERARCHICAL TRANSACTION",
				Mask:        rules.MASK_REQUIRED,
				Elements: rules.ElementSetRule{
					"01": {AcceptValues: []string{"0019"}},
					"02": {AcceptValues: []string{"00", "18"}},
					"06": {AcceptValues: []string{"31", "CH", "RP"}},
				},
			},
		},
		Composite: map[int]rules.LoopRule{
			0: {
				Segments: L1000ARule,
				Mask:     rules.MASK_REQUIRED,
				Name:     "1000A",
			},
			1: {
				Segments: L1000BRule,
				Mask:     rules.MASK_REQUIRED,
				Name:     "1000B",
			},
			2: {
				Segments:    L2000ARule,
				Mask:        rules.MASK_REQUIRED,
				RepeatCount: rules.GREATER_THAN_ONE,
				Name:        "2000A",
				Composite: rules.LoopSetRule{
					0: {
						Segments: L2010AARule,
						Mask:     rules.MASK_REQUIRED,
						Name:     "2010AA",
					},
					1: {
						Segments: L2010ABRule,
						Mask:     rules.MASK_OPTIONAL,
						Name:     "2010AB",
					},
					2: {
						Segments: L2010ACRule,
						Mask:     rules.MASK_OPTIONAL,
						Name:     "2010AC",
					},
					3: {
						Segments:    L2000BRule,
						Mask:        rules.MASK_REQUIRED,
						RepeatCount: rules.GREATER_THAN_ONE,
						Name:        "2000B",
						Composite: rules.LoopSetRule{
							0: {
								Segments: L2010BARule,
								Mask:     rules.MASK_REQUIRED,
								Name:     "2010BA",
							},
							1: {
								Segments: L2010BBRule,
								Mask:     rules.MASK_REQUIRED,
								Name:     "2010BB",
							},
							2: {
								Segments:    L2300Rule,
								Mask:        rules.MASK_OPTIONAL,
								RepeatCount: 100,
								Name:        "2300",
								Composite:   L2300Composite,
							},
							3: {
								Segments:    L2000CRule,
								Mask:        rules.MASK_OPTIONAL,
								RepeatCount: rules.GREATER_THAN_ONE,
								Name:        "2000C",
								Composite: rules.LoopSetRule{
									0: {
										Segments: L2010CARule,
										Mask:     rules.MASK_REQUIRED,
										Name:     "2010CA",
									},
									1: {
										Segments:    L2300Rule,
										Mask:        rules.MASK_REQUIRED,
										RepeatCount: 100,
										Name:        "2300",
										Composite:   L2300Composite,
									},
								},
							},
						},
					},
				},
			},
		},
	},
	SE: rules.SegmentRule{
		Name:        "SE",
		Description: "TRANSACTION SET TRAILER",
		Mask:        rules.MASK_REQUIRED,
		Elements:    rules.ElementSetRule{},
	},
}

var GroupRule = rules.GroupRule{
	GS: rules.SegmentRule{
		Name:        "GS",
		Description: "FUNCTIONAL GROUP HEADER",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"HC"}},
			"02": {Mask: rules.MASK_REQUIRED},
			"03": {Mask: rules.MASK_REQUIRED},
			"04": {Mask: rules.MASK_REQUIRED},
			"05": {Mask: rules.MASK_REQUIRED},
			"06": {Mask: rules.MASK_REQUIRED},
			"07": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"X"}},
			"08": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"005010X222A1", "005010X222A2"}},
		},
	},
	GE: rules.SegmentRule{
		Name:        "GE",
		Description: "FUNCTIONAL GROUP TRAILER",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED},
			"02": {Mask: rules.MASK_REQUIRED},
		},
	},
	Trans: TransactionSetRule,
}

var InterchangeRule = rules.InterchangeRule{
	Name: "837P(005010X222A1 / X222A2)",
	ISA: rules.SegmentRule{
		Name:        "ISA",
		Description: "INTERCHANGE CONTROL HEADER",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"00"}},
			"02": {Mask: rules.MASK_REQUIRED},
			"03": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"00"}},
			"04": {Mask: rules.MASK_REQUIRED},
			"05": {Mask: rules.MASK_REQUIRED},
			"06": {Mask: rules.MASK_REQUIRED},
			"07": {Mask: rules.MASK_REQUIRED},
			"08": {Mask: rules.MASK_REQUIRED},
			"09": {Mask: rules.MASK_REQUIRED},
			"10": {Mask: rules.MASK_REQUIRED},
			"11": {Mask: rules.MASK_REQUIRED},
			"12": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"00501"}},
			"13": {Mask: rules.MASK_REQUIRED},
			"14": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"0"}},
			"15": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"P", "T"}},
			"16": {Mask: rules.MASK_REQUIRED},
		},
	},
	IEA: rules.SegmentRule{
		Name:        "IEA",
		Description: "INTERCHANGE CONTROL TRAILER",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED},
			"02": {Mask: rules.MASK_REQUIRED},
		},
	},
	Group: GroupRule,
}

## Unreleased

ADDITIONS

- Add the CL1 segment (institutional claim code)

IMPROVEMENTS

- cmd/x12: support every built-in rule (`4010_810`, `4010_820`, `4010_835`, `4010_837i`, `5010_835`, `5010_837d`, `5010_837p`, `stp_820`)
- cmd/x12: `describe_file` detects the rule from GS08 when `-rule` is not given
- cmd/x12: `describe_file` exits with a non-zero code when a file cannot be read, parsed, or validated
- cmd/x12: `describe_rule` runs without arguments, and the usage text lists `-version`
- cmd/x12: `-version` shows the release version for `go install` and `make dist` builds

BUG FIXES

- rules: correct the names of the `rule_5010_835` and `rule_4010_837I` rules
- segments: SVC06 keeps the whole submitted procedure, like SVC01; it was read with the five-part dental composite, which dropped the fourth modifier and the description (`SVC.Field6` is now a `*ServiceProcedure`)
- segments: write an SV2 segment without a procedure code as `SV2*0120**100*UN*1`, not with `<nil>`, and validate SV201 and SV202 with their own rules
- segments: an HI segment has up to twelve codes
- rules: the 5010 835 rule follows the Stedi reference for the guide (https://www.stedi.com/edi/hipaa/transaction-set/835-W1): a transaction set has any number of provider adjustments (`PLB`; a second one failed the file), loop 2100 has the other subscriber (`NM1*GB`), loop 1000A has up to four additional payer identifications and needs the address and city of the payer, and a transaction set has one production date (`DTM*405`), a loop 2000 one `TS3` and a claim one corrected priority payer. Segments which the guide lists at one position are accepted in any order: the two `REF` of the header, the `PER` of loop 1000A, the `NM1` of loop 2100 after the patient, and the `REF` and `DTM` of loops 2100 and 2110. Descriptions use the names of the guide
- rules: the 5010 835 rule requires the first segment of loops 2000 (`LX`) and 2110 (`SVC`), as the guide does. Service segments without an `SVC` were read as a service of their own, so a claim without `LX`, a service without `SVC` and more than 99 `CAS` or `LQ` on one service were accepted

## v0.1.1 (Released 2026-09-25)

ADDITIONS

- Add rules for 4010 810, 4010 820, 4010 835, 4010 837I, 5010 835 and STP 820, with examples
- Add a control number validator

IMPROVEMENTS

- Transaction sets use a composite loop (`TransactionRule.Composite`) in place of the `Segments` and `Loops` fields
- Errors include the segment line and the stack of loops where the error occurred
- Reject non-numeric X12 trailer counts ([#45](https://github.com/moov-io/x12/pull/45))

BUG FIXES

- rule_5010_837p: fix the rule name and other fixes

BUILD

- Add fuzz tests seeded from the examples
- Update dependencies

## v0.1.0 (Released 2023-04-05)

INITIAL RELEASE

The v0.1.0 release is the first milestone for the x12 project. We have implemented a basic reader/writer for Files. Also included is support for Health Care Claim/Encounter: Dental (837D) and Health Care Claim Professional (837P) records. We encourage people to try out the library and any report features, bugs, issues, or other comments.

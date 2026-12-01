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
- rules: loop 2400 of the 5010 837P rule carries the segments which follow the dates (QTY, CN1, REF, AMT, NTE and HCP), so a service line with a line item control number (`REF*6R`) is accepted
- rules: the 5010 837P rule accepts a patient who is not the subscriber (loop 2000C): a subscriber needs no claim of their own, loop 2000C repeats, the patient contact (`PER`) of loop 2010CA is optional, and the first name, middle name and suffix of the patient are kept
- rules: the other-payer loops of the 5010 837P rule follow the guide: loop 2320 has up to five claim adjustments (`CAS`) and the remaining patient liability (`AMT*EAF`), and a service line has up to fifteen line adjudications (loop 2430), each with up to five adjustments
- rules: the 5010 837P rule accepts the report type `IR` in `PWK01` of the claim (it was listed as `R`), four secondary identifiers of the rendering provider (loop 2310B), three payer and two billing provider secondary identifiers in loop 2010BB, and an ordering provider without an address (loop 2420E)
- rules: the 5010 837P rule carries the conditions indicators (`CRC`) of loop 2300 (ambulance certification, patient condition for vision, homebound indicator and EPSDT referral) and of loop 2400 (ambulance certification, hospice employee indicator and DMERC condition indicator)
- rules: the 5010 837P rule accepts the currency of the billing provider (`CUR*85*CAD` in loop 2000A): the entity code `85` was required of CUR02, the currency, in place of CUR01
- rules: the 5010 837P rule accepts the providers of another payer (loops 2330C to 2330G), whose `NM1` has an entity code and a type only (`NM1*82*1`): a name was required
- rules: the 5010 837P rule requires the first segment of each optional loop, as the guide does (`NM1` of loops 2010AB, 2010AC, 2310A to 2310F, 2330C to 2330G and 2420B to 2420H, `HL` of 2000C, `CLM` of 2300, `SBR` of 2320, `LIN` of 2410, `SVD` of 2430 and `LQ` of 2440). A loop without it was accepted, such as an address with no provider name before it
- rules: the subscriber, payer and patient loops of the 5010 837P rule follow the Stedi reference for the guide (https://www.stedi.com/edi/hipaa/transaction-set/837-Q1): the contact of a subscriber (loop 2010BA) is a `PER` (it was declared as a `REF`), a pay-to plan (loop 2010AC) needs a `REF`, and the `REF` segments which the guide lists at one position are accepted in any order in loops 2010AC, 2010BA, 2010BB (up to five: three of the payer and two of the billing provider) and 2010CA
- rules: the claim loops of the 5010 837P rule follow the Stedi reference for the guide: the sixteen dates (`DTP`, up to 17) and the fourteen references (`REF`) of a claim are accepted in any order, with the two assumed and relinquished care dates; a referring provider has up to three secondary identifications (loop 2310A); another subscriber needs `OI` (loop 2320); the references of another payer are accepted in any order (loop 2330B); and the billing provider of another payer has up to two secondary identifications, not three (loop 2330G)
- rules: the line loops of the 5010 837P rule follow the Stedi reference for the guide: the dates of a line after the service date (`DTP`, up to ten) and its attachments (`PWK`, up to eleven) are accepted in any order; a line has up to two referring providers (loop 2420F) and any number of form identification codes (loop 2440, which had a `CAS` the guide does not have); in loop 2410 `CTP` is required and `REF` is used once
- rules: the 5010 837P rule accepts both identifiers of the guide, `005010X222A1` and `005010X222A2` (the label of the Stedi reference), in GS08 and ST03, and `describe_file` detects the rule from either; the descriptions of its segments are the names of the guide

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

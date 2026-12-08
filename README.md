# phonenumber
![Coverage](https://img.shields.io/badge/Coverage-99.3%25-brightgreen)
[![Run Tests](https://github.com/dongri/phonenumber/actions/workflows/run-tests.yml/badge.svg)](https://github.com/dongri/phonenumber/actions?query=branch%3Amaster)
## Description

golang port of AfterShip/phone

phonenumber is used to normalize the mobile phone or landline number into a E.164 format.

The common problem is user normally input the phone number in this way:

```
09061354467 or
090-6135-4467 or
(090) 6135-4467 or
819061354467 or
+819061354467 or
81(90) 6135-4467 or
+81(90) 6135-4467 or ...
```

What we want is always:

```
819061354467
```

## Installation
Run the following command to install the package:
```
go get github.com/dongri/phonenumber
```

## Usage

### Clearing format
In this case landline numbers will be an invalid result:
```go
import "github.com/dongri/phonenumber"

number := phonenumber.Parse("090-6135-4467", "JP")
fmt.Println(number)
// Output: 819061354467
```

In this case you can format numbers included landline numbers:
```go
import "github.com/dongri/phonenumber"

number := phonenumber.ParseWithLandLine("+371 65 552-336", "LV")
fmt.Println(number)
// Output: 37165552336
```

### Get country for number
```go
import "github.com/dongri/phonenumber"

// Get country with mobile and landline numbers
// Let's try to get country for Latvian landline number
includeLandLine := true
country := phonenumber.GetISO3166ByNumber("37165552336", includeLandLine)
fmt.Println(country.CountryName)
// Output: Latvia

// Get country with mobile numbers only
includeLandLine = false
country := phonenumber.GetISO3166ByNumber("37165552336", includeLandLine)
fmt.Println(country.CountryName)
// Output:
```

## Carrier lookup

Package `carrier` returns the carrier that holds a number's range and the
allocation prefix that matched:

```go
import "github.com/clerk/phonenumber/carrier"

name, prefix := carrier.Lookup("+447624457747")
fmt.Println(name, prefix)
// Output: Manx Telecom +447624
```

`Lookup` takes an E.164 number with a leading `+` and returns the entry for the
longest table prefix that matches the first 9 digits, the same way
`GetCarrierWithPrefixForNumber` in `nyaruka/phonenumbers` v1 does. It does not
check that the number is valid. Both values are empty when nothing matches or
the input is not `+` followed by digits.

The table in `carrier/data/carriers.txt` is generated from the English carrier
files (`resources/carrier/en`) of
[google/libphonenumber](https://github.com/google/libphonenumber), licensed
under Apache 2.0 (see `carrier/data/LICENSE`). `carrier.Version` is the tag it
was generated from. To regenerate, change the tag in the `go:generate` line in
`carrier/carrier.go` and run:

```
go generate ./carrier
```

The generator needs `git` and network access. Running the `Update carrier data`
workflow by hand does the same against the latest tag and opens a pull request
when the table changes.

## License
MIT. The carrier data in `carrier/data` is Apache 2.0.

package ianfstrict2

import "github.com/ianflanagan1/go-analyzer-exemptions/exemptions"

// Every exemption the preset gives an analyzer is in this file, in one
// function for each analyzer that takes them. An entry needs Ian's
// agreement, like any other loosening of a check.

// resultsReadOnFailure returns the functions whose results the tests of
// their own package may read beside an error or a false ok.
func resultsReadOnFailure() exemptions.OwnTests {
	return exemptions.OwnTests{
		"github.com/ianflanagan1/closeresourceafteruse.Use": "its tests check that the value beside an error is the zero value, which Use promises",
	}
}

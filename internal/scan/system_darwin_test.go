package scan

import "testing"

func TestParseZone(t *testing.T) {
	const zone = `; To direct clients to browse a different domain, substitute that domain in place of '@'
_uscan._tcp                                     PTR     Office\032MFP._uscan._tcp
Office\032MFP._uscan._tcp                       SRV     0 0 8080 mfp-1234.local. ; Replace with unicast FQDN of target host
Office\032MFP._uscan._tcp                       TXT     "txtvers=1" "ty=Office MFP 100" "rs=eSCL" "is=platen,adf" "duplex=T"
`
	list := parseZone(zone)
	want := Device{ID: "http://mfp-1234.local:8080/eSCL", Name: "Office MFP 100", Feeder: true, Duplex: true}
	if len(list) != 1 || list[0] != want {
		t.Fatalf("%+v", list)
	}
}

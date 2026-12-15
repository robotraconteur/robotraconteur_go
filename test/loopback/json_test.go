package loopback

import (
	"errors"
	"strings"
	"testing"

	rr "github.com/robotraconteur/robotraconteur_go/robotraconteur"
	ts1 "github.com/robotraconteur/robotraconteur_go/test/gen/com__robotraconteur__testing__testservice1"
)

// A codec for a client finds the service definitions the client pulled.
func TestJSONCodecForClient(t *testing.T) {
	r := connect(t)
	jc, err := rr.NewJSONCodecForClient(r)
	if err != nil {
		t.Fatal(err)
	}
	defer jc.Close()
	if jc.Node() != node {
		t.Fatal("codec node is not the client's node")
	}
	typ := "com.robotraconteur.testing.TestService1.teststruct2"
	vc := rr.StructureCodec[ts1.Teststruct2]()
	jc.SetEmbedServiceDefinitions(true)
	doc, err := rr.EncodeJSONDocumentWith(jc, vc, &ts1.Teststruct2{Mydat: []float64{1, 2}}, typ)
	if err != nil {
		t.Fatal(err)
	}
	// The embedded definitions come from the client, with the TestService2 import
	if !strings.Contains(doc, "service com.robotraconteur.testing.TestService1") {
		t.Fatalf("document: %s", doc)
	}
	v, typ2, err := rr.DecodeJSONDocumentWith(jc, vc, doc)
	if err != nil || typ2 != typ || len(v.Mydat) != 2 || v.Mydat[1] != 2 {
		t.Fatalf("decode: %+v %q %v", v, typ2, err)
	}

	var rerr *rr.Error
	if _, err := rr.NewJSONCodecForClient(1); !errors.As(err, &rerr) || rerr.Name != "RobotRaconteur.InvalidArgument" {
		t.Fatalf("not a client: %v", err)
	}
}

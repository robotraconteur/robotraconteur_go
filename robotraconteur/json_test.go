package robotraconteur

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
)

// Service definition of the hand written types of pack_test.go
const jsonTestRobdef = `service experimental.gotest
stdver 0.10

enum testenum
    a = 0,
    b = 1,
    c = 2
end

namedarray vec3
    field double x
    field double y
    field double z
end

pod testpod
    field int16 a
    field single[3] b
    field int32 c
end

struct teststruct
    field double d
    field int32[] a
    field string s
    field double{string} m
    field teststruct{list} l
    field varvalue v
    field testpod p
    field vec3 na
end
`

type jsonTestFactory struct{}

func (jsonTestFactory) ServiceName() string { return "experimental.gotest" }
func (jsonTestFactory) DefString() string   { return jsonTestRobdef }
func (jsonTestFactory) CreateStub(string, *StubBase) (any, error) {
	return nil, errors.New("no objects")
}
func (jsonTestFactory) CreateSkel(string, any, *SkelBase) (ServiceSkel, error) {
	return nil, errors.New("no objects")
}
func (jsonTestFactory) DownCastError(*Error) error { return nil }

func jsonTestCodec(t *testing.T) *JSONCodec {
	t.Helper()
	n := DefaultNode()
	if err := n.RegisterServiceType(jsonTestFactory{}); err != nil {
		t.Fatal(err)
	}
	jc, err := NewJSONCodec(n)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(jc.Close)
	return jc
}

// jsonRoundTrip encodes v as a value and as a document, decodes both, and checks the type of the document.
func jsonRoundTrip[T any](t *testing.T, jc *JSONCodec, c Codec[T], v T, typ string) (string, T, T) {
	t.Helper()
	j, err := EncodeJSONWith(jc, c, v, typ)
	if err != nil {
		t.Fatalf("encode %s: %v", typ, err)
	}
	if !json.Valid([]byte(j)) {
		t.Fatalf("encode %s: invalid JSON %q", typ, j)
	}
	v2, err := DecodeJSONWith(jc, c, j, typ)
	if err != nil {
		t.Fatalf("decode %s: %v", typ, err)
	}
	doc, err := EncodeJSONDocumentWith(jc, c, v, typ)
	if err != nil {
		t.Fatalf("encode document %s: %v", typ, err)
	}
	v3, typ3, err := DecodeJSONDocumentWith(jc, c, doc)
	if err != nil {
		t.Fatalf("decode document %s: %v", typ, err)
	}
	if typ3 != typ {
		t.Fatalf("document type %q, want %q", typ3, typ)
	}
	return j, v2, v3
}

func TestJSONNumbersAndStrings(t *testing.T) {
	jc := jsonTestCodec(t)

	j, err := EncodeJSON(jc, 1.5, "double")
	if err != nil || j != "1.5" {
		t.Fatalf("EncodeJSON double = %q, %v", j, err)
	}
	d, err := DecodeJSON[float64](jc, "1.5", "double")
	if err != nil || d != 1.5 {
		t.Fatalf("DecodeJSON double = %v, %v", d, err)
	}

	a := []int32{1, 2, 3}
	j, err = EncodeJSON(jc, a, "int32[]")
	if err != nil || j != "[1,2,3]" {
		t.Fatalf("EncodeJSON int32[] = %q, %v", j, err)
	}
	_, a2, a3 := jsonRoundTrip(t, jc, mustCodec[[]int32](t), a, "int32[]")
	if !reflect.DeepEqual(a2, a) || !reflect.DeepEqual(a3, a) {
		t.Fatalf("int32[] round trip: %v %v", a2, a3)
	}

	_, c2, _ := jsonRoundTrip(t, jc, mustCodec[[]complex128](t), []complex128{1 + 2i}, "cdouble[]")
	if !reflect.DeepEqual(c2, []complex128{1 + 2i}) {
		t.Fatalf("cdouble[] round trip: %v", c2)
	}

	_, i2, _ := jsonRoundTrip(t, jc, mustCodec[int64](t), -(1 << 62), "int64")
	if i2 != -(1 << 62) {
		t.Fatalf("int64 round trip: %v", i2)
	}

	_, s2, _ := jsonRoundTrip(t, jc, StringCodec(), "hello é", "string")
	if s2 != "hello é" {
		t.Fatalf("string round trip: %q", s2)
	}

	l := []string{"a", "b"}
	_, l2, _ := jsonRoundTrip(t, jc, ListCodec(StringCodec()), l, "string{list}")
	if !reflect.DeepEqual(l2, l) {
		t.Fatalf("string{list} round trip: %v", l2)
	}

	m := map[int32]string{1: "a", 5: "b"}
	_, m2, _ := jsonRoundTrip(t, jc, MapInt32Codec(StringCodec()), m, "string{int32}")
	if !reflect.DeepEqual(m2, m) {
		t.Fatalf("string{int32} round trip: %v", m2)
	}
}

func TestJSONNamedTypes(t *testing.T) {
	jc := jsonTestCodec(t)

	_, e2, _ := jsonRoundTrip(t, jc, EnumCodec[testEnum](), testEnum(2), "experimental.gotest.testenum")
	if e2 != 2 {
		t.Fatalf("enum round trip: %v", e2)
	}

	_, v2, _ := jsonRoundTrip(t, jc, NamedArrayCodec[testVec3, float64](), testVec3{1, 2, 3}, "experimental.gotest.vec3")
	if v2 != (testVec3{1, 2, 3}) {
		t.Fatalf("namedarray round trip: %v", v2)
	}

	p := testPod{A: 4, B: [3]float32{1, 2, 3}, C: 1}
	_, p2, _ := jsonRoundTrip(t, jc, PodCodec[testPod](), p, "experimental.gotest.testpod")
	if !reflect.DeepEqual(p2, p) {
		t.Fatalf("pod round trip: %v", p2)
	}

	s := &testStruct{D: 1.5, A: []int32{1}, S: "abc", M: map[string]float64{"k": 2}, V: []float64{3, 4},
		P: p, NA: testVec3{4, 5, 6}, L: []*testStruct{{S: "child", A: []int32{}, M: map[string]float64{}}}}
	typ := "experimental.gotest.teststruct"
	_, s2, s3 := jsonRoundTrip(t, jc, StructureCodec[testStruct](), s, typ)
	for _, r := range []*testStruct{s2, s3} {
		if r.D != 1.5 || r.S != "abc" || r.M["k"] != 2 || !reflect.DeepEqual(r.V, []float64{3, 4}) ||
			r.P != p || r.NA != s.NA || len(r.L) != 1 || r.L[0].S != "child" {
			t.Fatalf("structure round trip: %+v", r)
		}
	}

	// A nil structure is null
	j, err := EncodeJSONWith(jc, StructureCodec[testStruct](), nil, typ)
	if err != nil || j != "null" {
		t.Fatalf("EncodeJSON nil = %q, %v", j, err)
	}

	// Decode as any: the value is unpacked as a varvalue
	doc, err := EncodeJSONDocumentWith(jc, StructureCodec[testStruct](), s, typ)
	if err != nil {
		t.Fatal(err)
	}
	a, typ2, err := DecodeJSONDocument[any](jc, doc)
	if err != nil || typ2 != typ {
		t.Fatalf("DecodeJSONDocument[any] = %v, %v", typ2, err)
	}
	if as, ok := a.(*testStruct); !ok || as.S != "abc" {
		t.Fatalf("DecodeJSONDocument[any] value %T %+v", a, a)
	}
}

func TestJSONOptionsAndErrors(t *testing.T) {
	jc := jsonTestCodec(t)
	d := []float64{1, 2, 3}

	if jc.UseBase64() || jc.Base64ArrayLengthThreshold() != -1 || jc.Indent() != -1 || jc.EmbedServiceDefinitions() {
		t.Fatal("unexpected default options")
	}
	jc.SetUseBase64(true)
	j, err := EncodeJSON(jc, d, "double[]")
	if err != nil || !jc.UseBase64() || !strings.Contains(j, "$b64value") {
		t.Fatalf("SetUseBase64: %q, %v", j, err)
	}
	jc.SetUseBase64(false)
	jc.SetBase64ArrayLengthThreshold(2)
	j, _ = EncodeJSON(jc, d, "double[]")
	if jc.Base64ArrayLengthThreshold() != 2 || !strings.Contains(j, "$b64value") {
		t.Fatalf("SetBase64ArrayLengthThreshold(2): %q", j)
	}
	jc.SetBase64ArrayLengthThreshold(3)
	j, _ = EncodeJSON(jc, d, "double[]")
	if strings.Contains(j, "$b64value") {
		t.Fatalf("SetBase64ArrayLengthThreshold(3): %q", j)
	}
	d2, err := DecodeJSON[[]float64](jc, j, "double[]")
	if err != nil || !reflect.DeepEqual(d2, d) {
		t.Fatalf("decode: %v, %v", d2, err)
	}
	jc.SetIndent(2)
	j, _ = EncodeJSONDocument(jc, d, "double[]")
	if jc.Indent() != 2 || !strings.Contains(j, "\n") {
		t.Fatalf("SetIndent(2): %q", j)
	}
	jc.SetIndent(-1)
	jc.SetEmbedServiceDefinitions(true)
	j, err = EncodeJSONDocumentWith(jc, EnumCodec[testEnum](), testEnum(1), "experimental.gotest.testenum")
	if err != nil || !jc.EmbedServiceDefinitions() || !strings.Contains(j, "$robotraconteur-robdef") {
		t.Fatalf("SetEmbedServiceDefinitions: %q, %v", j, err)
	}

	// A definition added to the codec, not registered with the node
	if err := jc.AddServiceDefinition("service experimental.gojsononly\nstdver 0.10\nnamedarray v2\n    field double x\n    field double y\nend\n"); err != nil {
		t.Fatal(err)
	}
	if err := jc.AddServiceDefinition("not a robdef"); err == nil {
		t.Fatal("invalid robdef added")
	}

	var rerr *Error
	if _, err := DecodeJSON[[]float64](jc, "[1,", "double[]"); !errors.As(err, &rerr) ||
		rerr.Name != "RobotRaconteur.InvalidArgument" {
		t.Fatalf("invalid JSON: %v", err)
	}
	if _, err := EncodeJSON(jc, 1.0, "experimental.not_registered.S"); !errors.As(err, &rerr) ||
		rerr.Name != "RobotRaconteur.ServiceDefinitionError" {
		t.Fatalf("unknown type: %v", err)
	}
	if _, _, err := DecodeJSONDocument[float64](jc, "{"); err == nil {
		t.Fatal("invalid document decoded")
	}
	jc.Close()
	if _, err := EncodeJSON(jc, 1.0, "double"); !errors.As(err, &rerr) || rerr.Name != "RobotRaconteur.InvalidOperation" {
		t.Fatalf("closed codec: %v", err)
	}
}

func mustCodec[T any](t *testing.T) Codec[T] {
	t.Helper()
	c, err := CodecFor[T]()
	if err != nil {
		t.Fatal(err)
	}
	return c
}

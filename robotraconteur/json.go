package robotraconteur

import (
	"runtime"
	"sync"

	swig "github.com/robotraconteur/robotraconteur_go/robotraconteur/internal/swig"
)

// JSONCodec encodes and decodes values as JSON, using the Robot Raconteur JSON
// Encoding Standard as implemented by the core JsonCodec.
//
// A value is packed with its codec, as for a property or function argument,
// and the packed element is encoded; decoding is the reverse. Types are given
// as type strings, with named types fully qualified, for example "double[]" or
// "experimental.my_service.MyStruct{list}". Service definitions are taken
// from, in order of precedence: the $robotraconteur-robdef of the document
// being decoded, the definitions added with AddServiceDefinition or pulled by
// the client given to NewJSONCodecForClient, and the service types
// registered with the node.
//
// Go methods cannot have type parameters, so values are encoded and decoded
// with the functions EncodeJSON, DecodeJSON, EncodeJSONDocument and
// DecodeJSONDocument, which take the codec. A JSONCodec is not safe for
// concurrent use.
type JSONCodec struct {
	node *Node

	mu     sync.Mutex
	native swig.WrappedJsonCodec
}

// NewJSONCodec returns a codec that finds service types with n. A nil node
// selects DefaultNode. Call Close to release it.
func NewJSONCodec(n *Node) (*JSONCodec, error) {
	if n == nil {
		n = DefaultNode()
	}
	native, err := call(func() swig.WrappedJsonCodec { return swig.NewWrappedJsonCodec__SWIG_1(n.native) })
	if err != nil {
		return nil, err
	}
	c := &JSONCodec{node: n, native: native}
	runtime.SetFinalizer(c, (*JSONCodec).Close)
	return c, nil
}

// NewJSONCodecForClient returns a codec for the node of client, a client
// object reference, that also finds types in the service definitions the
// client pulled from its service. Call Close to release it.
func NewJSONCodecForClient(client any) (*JSONCodec, error) {
	b, err := stubBaseOf(client)
	if err != nil {
		return nil, err
	}
	c, err := NewJSONCodec(b.node)
	if err != nil {
		return nil, err
	}
	err = callVoid(func() {
		o := swig.SwigcptrWrappedServiceStub(b.inner.Swigcptr()).SwigGetRRObject()
		if o == nil || o.Swigcptr() == 0 {
			return
		}
		defer swig.DeleteRRObject(o)
		names := b.node.native.GetPulledServiceTypes(o)
		if swig.Rrgo_error_pending() {
			return
		}
		defer swig.DeleteVectorstring(names)
		for i := 0; i < int(names.Size()); i++ {
			d := b.node.native.GetPulledServiceType(o, names.Get(i))
			if swig.Rrgo_error_pending() {
				return
			}
			c.native.AddServiceDefinition(d)
			swig.DeleteServiceDefinition(d)
			if swig.Rrgo_error_pending() {
				return
			}
		}
	})
	if err != nil {
		c.Close()
		return nil, err
	}
	return c, nil
}

// Close releases the native codec. The codec cannot be used afterward.
func (c *JSONCodec) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.native != nil {
		swig.DeleteWrappedJsonCodec(c.native)
		c.native = nil
	}
	runtime.SetFinalizer(c, nil)
}

// Node returns the node the codec uses.
func (c *JSONCodec) Node() *Node { return c.node }

func (c *JSONCodec) nativeCodec() (swig.WrappedJsonCodec, error) {
	if c.native == nil {
		return nil, &Error{Code: CodeInvalidOperation, Name: "RobotRaconteur.InvalidOperation",
			Message: "JSONCodec is closed"}
	}
	return c.native, nil
}

// AddServiceDefinition adds a service definition, given as its text, used to
// find types. A definition with the same name as an existing one replaces it.
func (c *JSONCodec) AddServiceDefinition(def string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	native, err := c.nativeCodec()
	if err != nil {
		return err
	}
	return callVoid(func() {
		d := swig.NewServiceDefinition()
		defer swig.DeleteServiceDefinition(d)
		swig.SwigcptrServiceDefinition(d.Swigcptr()).FromString__SWIG_1(def)
		if swig.Rrgo_error_pending() {
			return
		}
		native.AddServiceDefinition(d)
	})
}

func (c *JSONCodec) set(f func(native swig.WrappedJsonCodec)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.native != nil {
		f(c.native)
	}
}

func jsonGet[T any](c *JSONCodec, f func(native swig.WrappedJsonCodec) T) T {
	c.mu.Lock()
	defer c.mu.Unlock()
	var zero T
	if c.native == nil {
		return zero
	}
	return f(c.native)
}

// SetUseBase64 writes numeric arrays as $b64value. Default false. Base64 is
// always accepted when decoding.
func (c *JSONCodec) SetUseBase64(use bool) {
	c.set(func(n swig.WrappedJsonCodec) { n.SetUseBase64(use) })
}

// UseBase64 reports whether numeric arrays are written as $b64value.
func (c *JSONCodec) UseBase64() bool {
	return jsonGet(c, func(n swig.WrappedJsonCodec) bool { return n.GetUseBase64() })
}

// SetBase64ArrayLengthThreshold writes arrays with more elements than
// threshold as $b64value, and shorter arrays in plain form. The length counts
// array elements, not bytes. A negative value (the default -1) disables the
// threshold. It has no effect when SetUseBase64 is true.
func (c *JSONCodec) SetBase64ArrayLengthThreshold(threshold int) {
	c.set(func(n swig.WrappedJsonCodec) { n.SetBase64ArrayLengthThreshold(int32(threshold)) })
}

// Base64ArrayLengthThreshold returns the array length threshold for
// $b64value, or -1 if it is disabled.
func (c *JSONCodec) Base64ArrayLengthThreshold() int {
	return jsonGet(c, func(n swig.WrappedJsonCodec) int { return int(n.GetBase64ArrayLengthThreshold()) })
}

// SetIndent sets the output formatting: a negative value (the default -1)
// writes compact output on one line, 0 writes one element per line with no
// indentation, and a positive value indents each level by that many spaces.
func (c *JSONCodec) SetIndent(indent int) {
	c.set(func(n swig.WrappedJsonCodec) { n.SetIndent(int32(indent)) })
}

// Indent returns the output formatting.
func (c *JSONCodec) Indent() int {
	return jsonGet(c, func(n swig.WrappedJsonCodec) int { return int(n.GetIndent()) })
}

// SetEmbedServiceDefinitions writes $robotraconteur-robdef with the service
// definitions used by a document. Default false.
func (c *JSONCodec) SetEmbedServiceDefinitions(embed bool) {
	c.set(func(n swig.WrappedJsonCodec) { n.SetEmbedServiceDefinitions(embed) })
}

// EmbedServiceDefinitions reports whether service definitions are embedded in
// documents.
func (c *JSONCodec) EmbedServiceDefinitions() bool {
	return jsonGet(c, func(n swig.WrappedJsonCodec) bool { return n.GetEmbedServiceDefinitions() })
}

func encodeJSON[T any](c *JSONCodec, vc Codec[T], v T, typ string, document bool) (string, error) {
	e, err := vc.Pack("value", v)
	if err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	native, err := c.nativeCodec()
	if err != nil {
		return "", err
	}
	var out string
	var cerr error
	err = callVoid(func() {
		m, err := toNative(e)
		if err != nil {
			cerr = err
			return
		}
		defer swig.DeleteMessageElement(m)
		if document {
			out = native.EncodeDocument(m, typ)
		} else {
			out = native.EncodeValue(m, typ)
		}
	})
	if err != nil {
		return "", err
	}
	return out, cerr
}

// decodeJSONElement decodes json. With document true it decodes a document and
// also returns its type.
func (c *JSONCodec) decodeJSONElement(json, typ string, document bool) (*Element, string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	native, err := c.nativeCodec()
	if err != nil {
		return nil, "", err
	}
	var out *Element
	var outType string
	var cerr error
	err = callVoid(func() {
		var m swig.MessageElement
		if document {
			doc := swig.SwigcptrWrappedJsonCodec(native.Swigcptr()).DecodeDocument__SWIG_1(json)
			if swig.Rrgo_error_pending() {
				return
			}
			defer swig.DeleteWrappedJsonDecodedDocument(doc)
			outType = doc.GetXtype()
			m = doc.GetValue()
		} else {
			m = swig.SwigcptrWrappedJsonCodec(native.Swigcptr()).DecodeValue__SWIG_1(json, typ)
			if swig.Rrgo_error_pending() {
				return
			}
		}
		defer swig.DeleteMessageElement(m)
		out, cerr = fromNative(m)
	})
	if err != nil {
		return nil, "", err
	}
	if cerr != nil {
		return nil, "", cerr
	}
	return out, outType, nil
}

// EncodeJSON encodes a value as JSON, without the document root, for values
// whose type is known to the reader. The value is packed with CodecFor[T].
func EncodeJSON[T any](c *JSONCodec, v T, typ string) (string, error) {
	vc, err := CodecFor[T]()
	if err != nil {
		return "", err
	}
	return encodeJSON(c, vc, v, typ, false)
}

// EncodeJSONWith is EncodeJSON with an explicit value codec, for maps, lists
// and other types that CodecFor does not cover.
func EncodeJSONWith[T any](c *JSONCodec, vc Codec[T], v T, typ string) (string, error) {
	return encodeJSON(c, vc, v, typ, false)
}

// EncodeJSONDocument encodes a value as a JSON document. The document root
// states the type, so DecodeJSONDocument does not need it.
func EncodeJSONDocument[T any](c *JSONCodec, v T, typ string) (string, error) {
	vc, err := CodecFor[T]()
	if err != nil {
		return "", err
	}
	return encodeJSON(c, vc, v, typ, true)
}

// EncodeJSONDocumentWith is EncodeJSONDocument with an explicit value codec.
func EncodeJSONDocumentWith[T any](c *JSONCodec, vc Codec[T], v T, typ string) (string, error) {
	return encodeJSON(c, vc, v, typ, true)
}

// DecodeJSON decodes a JSON value of a known type, without the document root,
// and unpacks it with CodecFor[T].
func DecodeJSON[T any](c *JSONCodec, json, typ string) (T, error) {
	vc, err := CodecFor[T]()
	if err != nil {
		var zero T
		return zero, err
	}
	return DecodeJSONWith(c, vc, json, typ)
}

// DecodeJSONWith is DecodeJSON with an explicit value codec.
func DecodeJSONWith[T any](c *JSONCodec, vc Codec[T], json, typ string) (T, error) {
	e, _, err := c.decodeJSONElement(json, typ, false)
	if err != nil {
		var zero T
		return zero, err
	}
	return vc.Unpack(e)
}

// DecodeJSONDocument decodes a JSON document, unpacks its value with
// CodecFor[T], and returns the value and the type stated by the document. T
// must match that type, or be any to unpack the value as a varvalue.
func DecodeJSONDocument[T any](c *JSONCodec, json string) (T, string, error) {
	vc, err := CodecFor[T]()
	if err != nil {
		var zero T
		return zero, "", err
	}
	return DecodeJSONDocumentWith(c, vc, json)
}

// DecodeJSONDocumentWith is DecodeJSONDocument with an explicit value codec.
func DecodeJSONDocumentWith[T any](c *JSONCodec, vc Codec[T], json string) (T, string, error) {
	var zero T
	e, typ, err := c.decodeJSONElement(json, "", true)
	if err != nil {
		return zero, "", err
	}
	v, err := vc.Unpack(e)
	if err != nil {
		return zero, "", err
	}
	return v, typ, nil
}

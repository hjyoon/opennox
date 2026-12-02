package glapi

import (
	"fmt"
	"strings"
	"unsafe"

	"github.com/ebitengine/purego"
)

const (
	ARRAY_BUFFER               = 0x8892
	BGRA                       = 0x80E1
	CLAMP_TO_EDGE              = 0x812F
	COLOR_BUFFER_BIT           = 0x00004000
	COMPILE_STATUS             = 0x8B81
	DEPTH_TEST                 = 0x0B71
	ELEMENT_ARRAY_BUFFER       = 0x8893
	FALSE                      = 0
	FLOAT                      = 0x1406
	FRAGMENT_SHADER            = 0x8B30
	INFO_LOG_LENGTH            = 0x8B84
	LINEAR                     = 0x2601
	LINK_STATUS                = 0x8B82
	NEAREST                    = 0x2600
	RGBA                       = 0x1908
	STATIC_DRAW                = 0x88E4
	TEXTURE0                   = 0x84C0
	TEXTURE_2D                 = 0x0DE1
	TEXTURE_MAG_FILTER         = 0x2800
	TEXTURE_MIN_FILTER         = 0x2801
	TEXTURE_WRAP_S             = 0x2802
	TEXTURE_WRAP_T             = 0x2803
	TRIANGLES                  = 0x0004
	UNPACK_ALIGNMENT           = 0x0CF5
	UNSIGNED_INT               = 0x1405
	UNSIGNED_SHORT_1_5_5_5_REV = 0x8366
	VERSION                    = 0x1F02
	VERTEX_SHADER              = 0x8B31
)

// The renderer uses this subset of the OpenGL 3.3 API.
var (
	ActiveTexture                 func(texture uint32)
	AttachShader                  func(program uint32, shader uint32)
	BindBuffer                    func(target uint32, buffer uint32)
	BindFragDataLocation          func(program uint32, color uint32, name *uint8)
	BindTexture                   func(target uint32, texture uint32)
	BindVertexArray               func(array uint32)
	BufferData                    func(target uint32, size int, data unsafe.Pointer, usage uint32)
	Clear                         func(mask uint32)
	ClearColor                    func(red float32, green float32, blue float32, alpha float32)
	CompileShader                 func(shader uint32)
	CreateProgram                 func() uint32
	CreateShader                  func(xtype uint32) uint32
	DeleteBuffers                 func(n int32, buffers *uint32)
	DeleteProgram                 func(program uint32)
	DeleteShader                  func(shader uint32)
	DeleteTextures                func(n int32, textures *uint32)
	DeleteVertexArrays            func(n int32, arrays *uint32)
	Disable                       func(cap uint32)
	DrawElements                  func(mode uint32, count int32, xtype uint32, indices unsafe.Pointer)
	EnableVertexAttribArray       func(index uint32)
	GenBuffers                    func(n int32, buffers *uint32)
	GenTextures                   func(n int32, textures *uint32)
	GenVertexArrays               func(n int32, arrays *uint32)
	GetAttribLocation             func(program uint32, name *uint8) int32
	GetIntegerv                   func(pname uint32, data *int32)
	GetProgramInfoLog             func(program uint32, bufSize int32, length *int32, infoLog *uint8)
	GetProgramiv                  func(program uint32, pname uint32, params *int32)
	GetShaderInfoLog              func(shader uint32, bufSize int32, length *int32, infoLog *uint8)
	GetShaderiv                   func(shader uint32, pname uint32, params *int32)
	GetString                     func(name uint32) *uint8
	GetUniformLocation            func(program uint32, name *uint8) int32
	LinkProgram                   func(program uint32)
	PixelStorei                   func(pname uint32, param int32)
	ShaderSource                  func(shader uint32, count int32, xstring **uint8, length *int32)
	TexImage2D                    func(target uint32, level int32, internalformat int32, width int32, height int32, border int32, format uint32, xtype uint32, pixels unsafe.Pointer)
	TexParameteri                 func(target uint32, pname uint32, param int32)
	TexSubImage2D                 func(target uint32, level int32, xoffset int32, yoffset int32, width int32, height int32, format uint32, xtype uint32, pixels unsafe.Pointer)
	Uniform1f                     func(location int32, v0 float32)
	Uniform1i                     func(location int32, v0 int32)
	UseProgram                    func(program uint32)
	VertexAttribPointerWithOffset func(index uint32, size int32, xtype uint32, normalized bool, stride int32, offset uintptr)
	Viewport                      func(x int32, y int32, width int32, height int32)
)

// Init loads the entry points for the OpenGL context current on this thread.
func Init() error {
	lookup, err := openGLFunctions()
	if err != nil {
		return err
	}
	for _, binding := range []struct {
		name   string
		target any
	}{
		{"glActiveTexture", &ActiveTexture},
		{"glAttachShader", &AttachShader},
		{"glBindBuffer", &BindBuffer},
		{"glBindFragDataLocation", &BindFragDataLocation},
		{"glBindTexture", &BindTexture},
		{"glBindVertexArray", &BindVertexArray},
		{"glBufferData", &BufferData},
		{"glClear", &Clear},
		{"glClearColor", &ClearColor},
		{"glCompileShader", &CompileShader},
		{"glCreateProgram", &CreateProgram},
		{"glCreateShader", &CreateShader},
		{"glDeleteBuffers", &DeleteBuffers},
		{"glDeleteProgram", &DeleteProgram},
		{"glDeleteShader", &DeleteShader},
		{"glDeleteTextures", &DeleteTextures},
		{"glDeleteVertexArrays", &DeleteVertexArrays},
		{"glDisable", &Disable},
		{"glDrawElements", &DrawElements},
		{"glEnableVertexAttribArray", &EnableVertexAttribArray},
		{"glGenBuffers", &GenBuffers},
		{"glGenTextures", &GenTextures},
		{"glGenVertexArrays", &GenVertexArrays},
		{"glGetAttribLocation", &GetAttribLocation},
		{"glGetIntegerv", &GetIntegerv},
		{"glGetProgramInfoLog", &GetProgramInfoLog},
		{"glGetProgramiv", &GetProgramiv},
		{"glGetShaderInfoLog", &GetShaderInfoLog},
		{"glGetShaderiv", &GetShaderiv},
		{"glGetString", &GetString},
		{"glGetUniformLocation", &GetUniformLocation},
		{"glLinkProgram", &LinkProgram},
		{"glPixelStorei", &PixelStorei},
		{"glShaderSource", &ShaderSource},
		{"glTexImage2D", &TexImage2D},
		{"glTexParameteri", &TexParameteri},
		{"glTexSubImage2D", &TexSubImage2D},
		{"glUniform1f", &Uniform1f},
		{"glUniform1i", &Uniform1i},
		{"glUseProgram", &UseProgram},
		{"glVertexAttribPointer", &VertexAttribPointerWithOffset},
		{"glViewport", &Viewport},
	} {
		addr, err := lookup(binding.name)
		if err != nil {
			return fmt.Errorf("load %s: %w", binding.name, err)
		}
		purego.RegisterFunc(binding.target, addr)
	}
	return nil
}

func Ptr[T any](data []T) unsafe.Pointer {
	return unsafe.Pointer(unsafe.SliceData(data))
}

func Str(value string) *byte {
	if !strings.HasSuffix(value, "\x00") {
		panic("OpenGL string must be NUL terminated")
	}
	return unsafe.StringData(value)
}

func GoStr(value *byte) string {
	if value == nil {
		return ""
	}
	size := 0
	for *(*byte)(unsafe.Add(unsafe.Pointer(value), size)) != 0 {
		size++
	}
	return string(unsafe.Slice(value, size))
}

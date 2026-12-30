package server

import (
	"fmt"
	"io"
	"os"
	"reflect"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

var (
	createFuncs    = make(map[string]unsafe.Pointer)
	initFuncs      = make(map[string]objectInitDefinition)
	initParseFuncs = map[string]ObjectParseFunc{
		"SkullInit":     objectDirectionInitParse,
		"DirectionInit": objectDirectionInitParse,
		"BreakInit":     objectBreakInitParse536910,
	}
	updateFuncs       = make(map[string]objectDefFunc)
	updateParseFuncs  = make(map[string]ObjectParseFunc)
	updateDataLayouts = make(map[unsafe.Pointer]objectCallbackDataLayout)
	collideFuncs      = make(map[string]objectDefFunc)
	collideParseFuncs = make(map[string]ObjectParseFunc)
	damageFuncs       = make(map[string]unsafe.Pointer)
	damageSoundFuncs  = make(map[string]unsafe.Pointer)
	deathFuncs        = make(map[string]objectDefFunc)
	deathParseFuncs   = make(map[string]ObjectParseFunc)
	dropFuncs         = make(map[string]unsafe.Pointer)
	dropParseFuncs    = map[string]ObjectParseFunc{
		"AudEventDrop": func(t *ObjectType, args []string) error {
			t.s.dropSoundTable.parse(t, args)
			return nil
		},
	}
	pickupFuncs      = make(map[string]unsafe.Pointer)
	pickupParseFuncs = map[string]ObjectParseFunc{
		"AudEventPickup": func(t *ObjectType, args []string) error {
			t.s.pickupSoundTable.parse(t, args)
			return nil
		},
	}
	xferFuncs = make(map[string]unsafe.Pointer)
	objXfer   = make(map[unsafe.Pointer]ObjectFileXferFunc)
)

var (
	DefaultDamage      unsafe.Pointer
	DefaultDamageSound unsafe.Pointer
	DefaultXfer        unsafe.Pointer
)

var (
	playerCreateToken_54CA40           byte
	homingProjectileUpdateToken_53AC00 byte
	spikeBlockUpdateToken_54FCC0       byte
	towerUpdateToken_54FCB0            byte
)

func init() {
	RegisterObjectCreate("NoCreate", nil)
	RegisterObjectCreateGo("PlayerCreate", unsafe.Pointer(&playerCreateToken_54CA40), playerCreateNoOp_54CA40)

	RegisterObjectInit("NoInit", nil, 0)
	registerObjectInitRecord[RewardMarkerInitData]("RewardMarkerInit", nil)
	registerObjectInitRecord[AnkhInitData]("AnkhInit", nil)

	RegisterObjectUpdate("NoUpdate", nil, 0)
	RegisterObjectUpdateGo("HomingProjectileUpdate", unsafe.Pointer(&homingProjectileUpdateToken_53AC00), homingProjectileUpdateNoOp_53AC00, 4)
	RegisterObjectUpdateGo("SpikeBlockUpdate", unsafe.Pointer(&spikeBlockUpdateToken_54FCC0), spikeBlockUpdateNoOp_54FCC0, 2200)
	RegisterObjectUpdateGo("TowerUpdate", unsafe.Pointer(&towerUpdateToken_54FCB0), towerUpdateNoOp_54FCB0, 8)
	RegisterObjectUpdate("WeaponArmorUpdate", nil, unsafe.Sizeof(WeaponArmorUpdateData{}))
	RegisterObjectUpdate("DamageRoundoffUpdate", nil, unsafe.Sizeof(WeaponArmorUpdateData{})) // used in demo instead of WeaponArmorUpdate

	RegisterObjectCollide("NoCollide", nil, 0)

	registerObjectUseRecord[AmmoUseData]("AmmoUse", nil)
	registerObjectUseRecord[BowUseData]("BowUse", nil)
}

// These four GAME.EXE handlers consist of RET at their PE32 entry. Their
// distinct callback identities still participate in type and object setup.
func playerCreateNoOp_54CA40(*Object)           {}
func homingProjectileUpdateNoOp_53AC00(*Object) {}
func spikeBlockUpdateNoOp_54FCC0(*Object)       {}
func towerUpdateNoOp_54FCB0(*Object)            {}

type ObjectParseFunc func(objt *ObjectType, args []string) error

type objectDefFunc struct {
	Func     unsafe.Pointer
	DataSize uintptr
}

func RegisterObjectCreate(name string, fnc unsafe.Pointer) {
	if _, ok := createFuncs[name]; ok {
		panic("already registered")
	}
	createFuncs[name] = fnc
}

// CreateFunc is the native-width counterpart of a thing.bin create callback.
// Restored handlers retain their legacy callback identity while receiving the
// live Go Object pointer directly.
type CreateFunc func(obj *Object)

var objCreate = ccall.NewFuncs(wrapForeignObjectCreate)

// RegisterObjectCreateGo preserves the callback identity stored in thing.bin
// while associating it with a pointer-width-safe Go implementation.
func RegisterObjectCreateGo(name string, cfnc unsafe.Pointer, fnc CreateFunc) {
	RegisterObjectCreate(name, cfnc)
	objCreate.Register(cfnc, fnc)
}

// CallObjectCreate dispatches restored handlers without re-entering C.
// Unrestored handlers retain the original indirect C callback path.
func CallObjectCreate(fnc unsafe.Pointer, obj *Object) {
	if fnc == nil {
		return
	}
	objCreate.Get(fnc)(obj)
}

// ObjectCreateHandler returns the callback selected for a named thing.bin
// create handler without invoking it.
func ObjectCreateHandler(name string) (unsafe.Pointer, bool) {
	fnc, ok := createFuncs[name]
	return fnc, ok
}

// objectInitDefinition describes a named GAME.EXE table row at 005C9AD8.
// MonsterInit and ShopkeeperInit share 004F0040 and have different data.
type objectInitDefinition struct {
	callback unsafe.Pointer
	record   reflect.Type
	rawSize  uintptr
}

func (d objectInitDefinition) dataSize() uintptr {
	if d.record != nil {
		return d.record.Size()
	}
	return d.rawSize
}

func registerObjectInitDefinition(name string, def objectInitDefinition) {
	if _, ok := initFuncs[name]; ok {
		panic("already registered")
	}
	initFuncs[name] = def
}

func RegisterObjectInit(name string, fnc unsafe.Pointer, sz uintptr) {
	registerObjectInitDefinition(name, objectInitDefinition{callback: fnc, rawSize: sz})
}

func registerObjectInitRecord[T any](name string, address unsafe.Pointer) {
	registerObjectInitDefinition(name, objectInitDefinition{callback: address, record: reflect.TypeFor[T]()})
}

// InitFunc is the native-width counterpart of a thing.bin initialization
// callback. The legacy callbacks have several return types, but both object
// insertion callers discard those results and observe only their side effects.
type InitFunc func(obj *Object)

var objInit = ccall.NewFuncs(wrapForeignObjectInit)

// RegisterObjectInitGo preserves the callback identity stored in thing.bin
// while associating it with a pointer-width-safe Go implementation.
func RegisterObjectInitGo(name string, cfnc unsafe.Pointer, fnc InitFunc, sz uintptr) {
	RegisterObjectInit(name, cfnc, sz)
	objInit.Register(cfnc, fnc)
}

// RegisterObjectInitRecordGo keeps record typing on the thing.bin name.
func RegisterObjectInitRecordGo[T any](name string, address unsafe.Pointer, fnc InitFunc) {
	registerObjectInitRecord[T](name, address)
	objInit.Register(address, fnc)
}

// CallObjectInit dispatches restored handlers without sending a native-width
// Object through a legacy PE32 callback. Unrestored handlers retain the
// original indirect C callback path.
func CallObjectInit(fnc unsafe.Pointer, obj *Object) {
	if fnc == nil {
		return
	}
	objInit.Get(fnc)(obj)
}

// ObjectInitHandler returns the callback and parser-data size selected for a
// named thing.bin initialization handler.
func ObjectInitHandler(name string) (unsafe.Pointer, uintptr, bool) {
	def, ok := initFuncs[name]
	return def.callback, def.dataSize(), ok
}

func RegisterObjectUpdate(name string, fnc unsafe.Pointer, sz uintptr) {
	if _, ok := updateFuncs[name]; ok {
		panic("already registered")
	}
	updateFuncs[name] = objectDefFunc{Func: fnc, DataSize: sz}
	if fnc != nil && sz != 0 {
		updateDataLayouts[fnc] = objectCallbackDataLayout{name: name, size: sz}
	}
}

type objectCallbackDataLayout struct {
	name   string
	size   uintptr
	record reflect.Type
}

// UpdateFunc is the native-width counterpart of a thing.bin update callback.
// Restored handlers are selected by the legacy callback address that remains
// stored in Object.Update, but receive the live Go Object pointer directly.
type UpdateFunc func(obj *Object)

// NOX_TRACE_C_UPDATES=1 writes the callback identity immediately before every
// unrestored C object update. A registered handler name can be used instead of
// 1 to limit the output after the first reproduction identifies the handler.
var traceCObjectUpdates = os.Getenv("NOX_TRACE_C_UPDATES")

func objectUpdateName(cfnc unsafe.Pointer) string {
	for name, def := range updateFuncs {
		if def.Func == cfnc {
			return name
		}
	}
	return "<unregistered>"
}

func writeCObjectUpdateTrace(w io.Writer, name string, cfnc unsafe.Pointer, obj *Object) {
	fmt.Fprintf(w, "NOX_C_UPDATE name=%q callback=%p object=%p data=%p type=%d extent=%d\n",
		name, cfnc, obj, obj.UpdateData, obj.TypeInd, obj.Extent)
}

var objUpdate = ccall.NewFuncs(wrapForeignObjectUpdate)

// RegisterObjectUpdateGo preserves the callback identity used by thing.bin
// while associating it with a pointer-width-safe Go implementation.
func RegisterObjectUpdateGo(name string, cfnc unsafe.Pointer, fnc UpdateFunc, sz uintptr) {
	RegisterObjectUpdate(name, cfnc, sz)
	BindObjectUpdateAddressGo(cfnc, fnc)
}

// RegisterObjectUpdateRecordGo links a thing.bin update to its Go record type.
func RegisterObjectUpdateRecordGo[T any](name string, address unsafe.Pointer, fnc UpdateFunc) {
	record := reflect.TypeFor[T]()
	RegisterObjectUpdateGo(name, address, fnc, record.Size())
	updateDataLayouts[address] = objectCallbackDataLayout{name: name, size: record.Size(), record: record}
}

// BindObjectUpdateGo selects a native handler for an update that legacy has
// already registered. This lets the outer server supply runtime dependencies
// without changing the callback address stored in thing.bin objects.
func BindObjectUpdateGo(name string, fnc UpdateFunc) {
	def, ok := updateFuncs[name]
	if !ok || def.Func == nil || fnc == nil {
		panic("invalid native object update binding: " + name)
	}
	BindObjectUpdateAddressGo(def.Func, fnc)
}

// BindObjectUpdateAddressGo binds an update assigned directly to an object.
func BindObjectUpdateAddressGo(address unsafe.Pointer, fnc UpdateFunc) {
	objUpdate.Register(address, fnc)
}

// BindObjectUpdateAddressWithDataGo records the data layout of a runtime-only
// update. Its address is assigned to live objects outside the thing.bin parser.
func BindObjectUpdateAddressWithDataGo(name string, address unsafe.Pointer, fnc UpdateFunc, size uintptr) {
	BindObjectUpdateAddressGo(address, fnc)
	updateDataLayouts[address] = objectCallbackDataLayout{name: name, size: size}
}

// BindObjectUpdateRecordGo links a runtime callback to the record it reuses.
func BindObjectUpdateRecordGo[T any](name string, address unsafe.Pointer, fnc UpdateFunc) {
	record := reflect.TypeFor[T]()
	BindObjectUpdateAddressWithDataGo(name, address, fnc, record.Size())
	updateDataLayouts[address] = objectCallbackDataLayout{name: name, size: record.Size(), record: record}
}

// CallObjectUpdate dispatches restored handlers without re-entering C.
// Unrestored handlers retain the original indirect C callback path.
func CallObjectUpdate(fnc unsafe.Pointer, obj *Object) {
	if fnc == nil {
		return
	}
	objUpdate.Get(fnc)(obj)
}

func validateObjectUpdateBinding(address unsafe.Pointer) error {
	if address == nil {
		return nil
	}
	update, registered := objUpdate.Lookup(address)
	if update != nil || (!registered && objUpdate.HasFallback()) {
		return nil
	}
	return fmt.Errorf("update %q has no native Go binding", objectUpdateName(address))
}

func (s *serverObjects) validateObjectUpdateData(obj *Object, callback unsafe.Pointer) error {
	layout, ok := updateDataLayouts[callback]
	if !ok {
		return nil
	}
	size, registered := alloc.AllocationSize(obj.UpdateData)
	if !registered || size < layout.size {
		return fmt.Errorf("update %q requires %d bytes of update data, has %d", layout.name, layout.size, size)
	}
	// The allocator supplies the size of a borrowed record. The pool supplies
	// the record type when the live pointer still refers to its own clone.
	if layout.record != nil {
		if owned, ok := s.instanceAllocations[obj]; ok && obj.UpdateData == owned.update && owned.updateRecord != layout.record {
			return fmt.Errorf("update %q requires %v, instance was created with %v", layout.name, layout.record, owned.updateRecord)
		}
	}
	return nil
}

func (s *serverObjects) validateLiveObjectUpdate(obj *Object) error {
	if err := validateObjectUpdateBinding(obj.Update); err != nil {
		return err
	}
	return s.validateObjectUpdateData(obj, obj.Update)
}

// CheckMapObjectUpdateBindings checks the live update identities and their
// storage after map loading and player/companion restoration.
func (s *Server) CheckMapObjectUpdateBindings() error {
	for _, head := range [...]*Object{s.Objs.First(), s.Objs.FirstPending(), s.Objs.MissileList} {
		for obj := head; obj != nil; obj = obj.Next() {
			if obj.Flags().Has(object.FlagDestroyed) {
				continue
			}
			if err := s.Objs.validateLiveObjectUpdate(obj); err != nil {
				if typ := s.Types.ByInd(int(obj.TypeInd)); typ != nil {
					return fmt.Errorf("object %q (script ID %d): %w", typ.ID(), obj.ScriptIDVal, err)
				}
				return fmt.Errorf("object type %d (script ID %d): %w", obj.TypeInd, obj.ScriptIDVal, err)
			}
		}
	}
	return nil
}

// ObjectUpdateHandler returns the exact registered update callback and data
// size for name. This exposes the native contract selected while loading a
// thing.bin object type without invoking the callback.
func ObjectUpdateHandler(name string) (unsafe.Pointer, uintptr, bool) {
	def, ok := updateFuncs[name]
	return def.Func, def.DataSize, ok
}

func RegisterObjectUpdateParse(name string, fnc ObjectParseFunc) {
	if _, ok := updateParseFuncs[name]; ok {
		panic("already registered")
	}
	updateParseFuncs[name] = fnc
}

func RegisterObjectCollide(name string, fnc unsafe.Pointer, sz uintptr) {
	if _, ok := collideFuncs[name]; ok {
		panic("already registered")
	}
	collideFuncs[name] = objectDefFunc{Func: fnc, DataSize: sz}
}

// CollideFunc is the native-width counterpart of a thing.bin collision
// callback. Collision normals are optional, so collision may be nil.
type CollideFunc func(obj, other *Object, collision unsafe.Pointer)

var objCollide = ccall.NewFuncs(wrapForeignObjectCollide)

// RegisterObjectCollideGo preserves the C callback identity stored in object
// definitions while associating it with a pointer-width-safe Go handler.
func RegisterObjectCollideGo(name string, cfnc unsafe.Pointer, fnc CollideFunc, sz uintptr) {
	RegisterObjectCollide(name, cfnc, sz)
	objCollide.Register(cfnc, fnc)
}

// CallObjectCollide dispatches restored handlers without sending live object
// pointers through an indirect C call. Unrestored handlers retain the legacy
// callback path until their Go implementation is bound here.
func CallObjectCollide(fnc unsafe.Pointer, obj, other *Object, collision unsafe.Pointer) {
	if fnc == nil {
		return
	}
	objCollide.Get(fnc)(obj, other, collision)
}

// ObjectCollideHandler returns the callback and parser-data size selected for
// a named thing.bin collision handler.
func ObjectCollideHandler(name string) (unsafe.Pointer, uintptr, bool) {
	def, ok := collideFuncs[name]
	return def.Func, def.DataSize, ok
}

func RegisterObjectCollideParse(name string, fnc ObjectParseFunc) {
	if _, ok := collideParseFuncs[name]; ok {
		panic("already registered")
	}
	collideParseFuncs[name] = fnc
}

type UseFuncPtr struct {
	Ptr unsafe.Pointer
}

func (p UseFuncPtr) Get() UseFunc {
	use := objUse.Get(p.Ptr)
	if use == nil {
		return nil
	}
	return func(owner, item *Object) bool { return use(owner, item) != 0 }
}

type UseFunc func(owner, item *Object) bool

// UseResultFunc returns the signed DWORD produced by an original Use callback.
type UseResultFunc func(owner, item *Object) int32

func (use UseFunc) asResultFunc() UseResultFunc {
	if use == nil {
		return nil
	}
	return func(owner, item *Object) int32 {
		if use(owner, item) {
			return 1
		}
		return 0
	}
}

var (
	objUse               = ccall.NewFuncs(wrapForeignObjectUse)
	useFuncs             = make(map[string]*objectUseDefinition)
	useParseFuncs        = make(map[string]ObjectParseFunc)
	useRecordsByCallback = make(map[unsafe.Pointer]*objectUseDefinition)
)

// A USE entry in GAME.EXE 005C8DD8 is selected by name at 005363F0
// (PE32 0x1363F0). Its callback and data size are separate fields.
type objectUseDefinition struct {
	objectDefFunc
	name   string
	record reflect.Type
}

func registerObjectUseDefinition(name string, callback unsafe.Pointer, size uintptr, record reflect.Type) *objectUseDefinition {
	if _, ok := useFuncs[name]; ok {
		panic("already registered")
	}
	definition := &objectUseDefinition{
		objectDefFunc: objectDefFunc{Func: callback, DataSize: size},
		name:          name,
		record:        record,
	}
	useFuncs[name] = definition
	return definition
}

func RegisterObjectUseC(name string, address unsafe.Pointer, size uintptr) {
	registerObjectUseDefinition(name, address, size, nil)
}

func RegisterObjectUse(name string, address unsafe.Pointer, use UseFunc, size uintptr) {
	registerObjectUseDefinition(name, address, size, nil)
	objUse.Register(address, use.asResultFunc())
}

func registerObjectUseRecord[T any, P interface {
	*T
	UseData
}](name string, address unsafe.Pointer) *objectUseDefinition {
	record := reflect.TypeFor[T]()
	return registerObjectUseDefinition(name, address, record.Size(), record)
}

// RegisterObjectUseRecordGo uses the same record type for archive sizing and
// for Go replacements of the use data on a live instance.
func RegisterObjectUseRecordGo[T any, P interface {
	*T
	UseData
}](name string, address unsafe.Pointer, fnc UseFunc) {
	RegisterObjectUseRecordResultGo[T, P](name, address, fnc.asResultFunc())
}

// RegisterObjectUseRecordResultGo binds a typed Use record and a callback that
// already returns the original signed DWORD.
func RegisterObjectUseRecordResultGo[T any, P interface {
	*T
	UseData
}](name string, address unsafe.Pointer, fnc UseResultFunc) {
	useRecordsByCallback[address] = registerObjectUseRecord[T, P](name, address)
	objUse.Register(address, fnc)
}

func checkObjectUseReplacement(callback unsafe.Pointer, data UseData) unsafe.Pointer {
	definition, checked := useRecordsByCallback[callback]
	if checked && reflect.TypeOf(data) != reflect.PointerTo(definition.record) {
		panic(fmt.Errorf("use %q requires *%v, got %T", definition.name, definition.record, data))
	}
	if data == nil {
		return nil
	}
	ptr := data.UseDataPtr()
	if checked {
		if size, owned := alloc.AllocationSize(ptr); !owned || size < definition.DataSize {
			panic(fmt.Errorf("use %q requires an owned %d-byte record, has %d", definition.name, definition.DataSize, size))
		}
	}
	return ptr
}

func RegisterObjectUseParse(name string, fnc ObjectParseFunc) {
	if _, ok := useParseFuncs[name]; ok {
		panic("already registered")
	}
	useParseFuncs[name] = fnc
}

func RegisterObjectDamage(name string, fnc unsafe.Pointer) {
	if _, ok := damageFuncs[name]; ok {
		panic("already registered")
	}
	damageFuncs[name] = fnc
}

// DamageFunc is the native-width counterpart of a thing.bin damage callback.
// Damage callbacks are especially likely to be reached from legacy C code, so
// restored handlers must not round their object arguments through PE32 ints.
type DamageFunc func(target, source, weapon *Object, damage int32, typ object.DamageType) bool

var objDamage = ccall.NewFuncs(func(cfnc unsafe.Pointer) DamageFunc {
	return func(target, source, weapon *Object, damage int32, typ object.DamageType) bool {
		// Unrestored callbacks still use five C ints internally. They are valid
		// on PE32 targets only; invoking one with a 64-bit object address would
		// silently truncate it before the first field access.
		if unsafe.Sizeof(uintptr(0)) != 4 {
			return false
		}
		return callForeignObjectDamage(cfnc, target, source, weapon, damage, typ)
	}
})

// RegisterObjectDamageGo preserves the public C callback identity stored in
// object definitions while associating it with a pointer-width Go handler.
func RegisterObjectDamageGo(name string, cfnc unsafe.Pointer, fnc DamageFunc) {
	RegisterObjectDamage(name, cfnc)
	objDamage.Register(cfnc, fnc)
}

// LookupObjectDamageGo resolves a registered Go damage callback by its C address.
func LookupObjectDamageGo(fnc unsafe.Pointer) DamageFunc {
	if fnc == nil {
		return nil
	}
	handler, _ := objDamage.Lookup(fnc)
	return handler
}

// CallObjectDamage dispatches restored callbacks without an indirect PE32 C
// call. Unknown callbacks retain their original path on 32-bit targets and
// fail closed on wider targets until their implementation is restored.
func CallObjectDamage(
	fnc unsafe.Pointer,
	target, source, weapon *Object,
	damage int32,
	typ object.DamageType,
) bool {
	if fnc == nil {
		return false
	}
	return objDamage.Get(fnc)(target, source, weapon, damage, typ)
}

// callObjectDamageNativeResult preserves the integer result expected by the
// restored collision contracts while routing the callback through the
// native-width damage registry. On 64-bit hosts, CallObjectDamage deliberately
// refuses unknown PE32 callbacks instead of truncating object pointers through
// the legacy five-int function-call bridge.
func callObjectDamageNativeResult(
	fnc unsafe.Pointer,
	target, source, weapon *Object,
	damage int32,
	typ object.DamageType,
) int32 {
	if CallObjectDamage(fnc, target, source, weapon, damage, typ) {
		return 1
	}
	return 0
}

func RegisterObjectDamageSound(name string, fnc unsafe.Pointer) {
	if _, ok := damageSoundFuncs[name]; ok {
		panic("already registered")
	}
	damageSoundFuncs[name] = fnc
}

func RegisterObjectDeath(name string, fnc unsafe.Pointer, sz uintptr) {
	if _, ok := deathFuncs[name]; ok {
		panic("already registered")
	}
	deathFuncs[name] = objectDefFunc{Func: fnc, DataSize: sz}
}

// DeathFunc is the native-width counterpart of a registered legacy death
// callback. The object remains a Go pointer all the way to handlers restored
// in Go, avoiding an unnecessary indirect C call through the PE32 boundary.
type DeathFunc func(obj *Object)

var objDeath = ccall.NewFuncs(wrapForeignObjectDeath)

// RegisterObjectDeathGo registers the public C callback identity used by
// thing.bin together with its native Go implementation.
func RegisterObjectDeathGo(name string, cfnc unsafe.Pointer, fnc DeathFunc, sz uintptr) {
	RegisterObjectDeath(name, cfnc, sz)
	objDeath.Register(cfnc, fnc)
}

// CallObjectDeath dispatches restored handlers without converting the object
// through C. Unrestored handlers retain the exact legacy indirect-call path.
func CallObjectDeath(fnc unsafe.Pointer, obj *Object) {
	objDeath.Get(fnc)(obj)
}

func RegisterObjectDeathParse(name string, fnc ObjectParseFunc) {
	if _, ok := deathParseFuncs[name]; ok {
		panic("already registered")
	}
	deathParseFuncs[name] = fnc
}

// ObjectDeathHandler returns the exact registered death callback and parser
// data size for name. It is useful for checking that a type loaded from
// thing.bin retained the intended native callback contract.
func ObjectDeathHandler(name string) (unsafe.Pointer, uintptr, bool) {
	def, ok := deathFuncs[name]
	return def.Func, def.DataSize, ok
}

type DropFuncPtr struct {
	Ptr unsafe.Pointer
}

func (p DropFuncPtr) Get() DropFunc {
	if p.Ptr == nil {
		return nil
	}
	return objDrop.Get(p.Ptr)
}

type DropFunc func(obj, obj2 *Object, pos *types.Pointf) int32

var objDrop = ccall.NewFuncs(wrapForeignObjectDrop)

func RegisterObjectDropC(name string, cfnc unsafe.Pointer) {
	if _, ok := dropFuncs[name]; ok {
		panic("already registered")
	}
	dropFuncs[name] = cfnc
}

func RegisterObjectDrop(name string, cfnc unsafe.Pointer, fnc DropFunc) {
	if _, ok := dropFuncs[name]; ok {
		panic("already registered")
	}
	dropFuncs[name] = cfnc
	objDrop.Register(cfnc, fnc)
}

// ObjectDropHandler returns the callback identity registered for name. The
// returned wrapper dispatches to a native Go implementation when one exists.
func ObjectDropHandler(name string) (DropFuncPtr, bool) {
	cfnc, ok := dropFuncs[name]
	return DropFuncPtr{Ptr: cfnc}, ok
}

type PickupFuncPtr struct {
	Ptr unsafe.Pointer
}

func (p PickupFuncPtr) Get() PickupFunc {
	if p.Ptr == nil {
		return nil
	}
	return objPickup.Get(p.Ptr)
}

// CallInt32 preserves the two signed scalar arguments and full result word
// used by inventory placement.
func (p PickupFuncPtr) CallInt32(owner, item *Object, reportPickup, reportEquip int32) int32 {
	if fnc := objPickupResults[p.Ptr]; fnc != nil {
		return fnc(owner, item, reportPickup, reportEquip)
	}
	return callForeignObjectPickup(p.Ptr, owner, item, uintptr(reportPickup), uintptr(reportEquip))
}

type PickupFunc func(owner, item *Object, reportPickup, reportEquip int) bool
type PickupResultFunc func(owner, item *Object, reportPickup, reportEquip int32) int32

var objPickupResults = make(map[unsafe.Pointer]PickupResultFunc)

var objPickup = ccall.NewFuncs(wrapForeignObjectPickup)

func RegisterObjectPickupC(name string, cfnc unsafe.Pointer) {
	if _, ok := pickupFuncs[name]; ok {
		panic("already registered")
	}
	pickupFuncs[name] = cfnc
}

func RegisterObjectPickup(name string, cfnc unsafe.Pointer, fnc PickupFunc) {
	if _, ok := pickupFuncs[name]; ok {
		panic("already registered")
	}
	pickupFuncs[name] = cfnc
	objPickup.Register(cfnc, fnc)
}

// RegisterObjectPickupResult binds both Go callers to a pickup with its
// original signed result and retains the registered callback address.
func RegisterObjectPickupResult(name string, addr unsafe.Pointer, fnc PickupResultFunc) {
	RegisterObjectPickup(name, addr, func(owner, item *Object, reportPickup, reportEquip int) bool {
		return fnc(owner, item, int32(reportPickup), int32(reportEquip)) != 0
	})
	objPickupResults[addr] = fnc
}

// ObjectPickupHandler returns the exact registered pickup callback for name.
// It is useful for constructing objects whose handler is selected at runtime
// instead of inherited from thing.bin.
func ObjectPickupHandler(name string) (PickupFuncPtr, bool) {
	cfnc, ok := pickupFuncs[name]
	return PickupFuncPtr{Ptr: cfnc}, ok
}

func RegisterObjectXfer(name string, fnc unsafe.Pointer) {
	if _, ok := xferFuncs[name]; ok {
		panic("already registered")
	}
	xferFuncs[name] = fnc
}

// ObjectXferFunc transfers an object using the active map or save stream.
// The optional map context and signed result retain their original ABI widths.
type ObjectXferFunc func(obj *Object, context unsafe.Pointer) int32

// RegisterObjectXferGo binds the existing callback address to a typed Go call.
func RegisterObjectXferGo(name string, addr unsafe.Pointer, fnc ObjectXferFunc) {
	if fnc == nil {
		RegisterObjectXferOnFile(name, addr, nil)
		return
	}
	RegisterObjectXferOnFile(name, addr, func(file *cryptfile.CryptFile, obj *Object, context unsafe.Pointer) int32 {
		return callObjectXferWithActiveFile(file, func() int32 { return fnc(obj, context) })
	})
}

// ObjectFileXferFunc transfers an object on the caller's map or save stream.
type ObjectFileXferFunc func(file *cryptfile.CryptFile, obj *Object, context unsafe.Pointer) int32

// RegisterObjectXferOnFile binds a legacy callback address to a file-aware Go transfer.
func RegisterObjectXferOnFile(name string, addr unsafe.Pointer, fnc ObjectFileXferFunc) {
	RegisterObjectXfer(name, addr)
	objXfer[addr] = fnc
}

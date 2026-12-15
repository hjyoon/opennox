package server

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"slices"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
)

// Nox_server_mapRWScriptData_504F90 handles map ScriptData at GAME.EXE
// 00504F90, PE32 file offset 0x104F90.
func (s *Server) Nox_server_mapRWScriptData_504F90(cf *cryptfile.CryptFile, _ unsafe.Pointer) error {
	if cf.ReadOnly() {
		return s.readMapScriptData_504F90(cf)
	}
	return s.writeMapScriptData_504F90(cf)
}

func (s *Server) readMapScriptData_504F90(cf *cryptfile.CryptFile) error {
	if version, err := cf.ReadU16(); err != nil {
		return err
	} else if int16(version) > 1 {
		return fmt.Errorf("unsupported script data version: %d", version)
	}
	if hasScriptData, err := cf.ReadU8(); err != nil {
		return err
	} else if hasScriptData == 0 {
		return nil
	}
	scripts := s.NoxScriptVM.Funcs()
	if len(scripts) < 2 {
		return errors.New("map script data has no global script function")
	}
	globalValues := scripts[1].AllLocals()
	// 00505011 transfers the entire global-variable array as one crypt item.
	savedValues := make([]byte, 4*len(globalValues))
	if err := readScriptDataItem(cf, savedValues); err != nil {
		return err
	}
	// GAME.EXE 00505011 restores global words before 0050502F loads timers.
	// Keep the previous words so an incomplete timer block can roll back.
	previousValues := slices.Clone(globalValues)
	for i := range globalValues {
		globalValues[i] = binary.LittleEndian.Uint32(savedValues[4*i : 4*i+4])
	}
	if err := s.LoadActivators(cf); err != nil {
		copy(globalValues, previousValues)
		return err
	}
	return nil
}

func (s *Server) writeMapScriptData_504F90(cf *cryptfile.CryptFile) error {
	if err := cf.WriteU16(1); err != nil {
		return err
	}
	scripts := s.NoxScriptVM.Funcs()
	if len(scripts) < 2 || !noxflags.HasGame(noxflags.GameHost) || noxflags.HasGame(noxflags.GameMapGeneration) {
		return cf.WriteU8(0)
	}
	if err := cf.WriteU8(1); err != nil {
		return err
	}
	globalValues := scripts[1].AllLocals()
	savedValues := make([]byte, 0, 4*len(globalValues))
	for _, value := range globalValues {
		savedValues = binary.LittleEndian.AppendUint32(savedValues, value)
	}
	if count, err := cf.Write(savedValues); err != nil {
		return err
	} else if count != len(savedValues) {
		return io.ErrShortWrite
	}
	return s.SaveActivators(cf)
}

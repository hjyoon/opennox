package server

import (
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/unit/ai"
)

func init() {
	RegisterAIAction(AIActionWait{})
	RegisterAIAction(AIActionWaitRel{})
	RegisterAIAction(AIActionMorphIntoChest{})
	RegisterAIAction(AIActionMorphBackToSelf{})
	RegisterAIAction(AIActionDropObj{})
	RegisterAIAction(AIActionFindObj{})
}

type AIActionWait struct{}

func (AIActionWait) Type() ai.ActionType {
	return ai.ACTION_WAIT
}
func (AIActionWait) Start(_ *Object) {}
func (AIActionWait) End(_ *Object)   {}

// Update expires the wait at the absolute frame as GAME.EXE 00544960 does.
func (AIActionWait) Update(u *Object) {
	s := u.Server()
	ud := u.UpdateDataMonster()
	if s.Frame() >= ud.AIStackHead().ArgU32(0) {
		u.MonsterPopAction()
	}
}

func (AIActionWait) Cancel(u *Object) {
	u.MonsterPopAction()
}

type AIActionWaitRel struct{}

func (AIActionWaitRel) Type() ai.ActionType {
	return ai.ACTION_WAIT_RELATIVE
}
func (AIActionWaitRel) Start(_ *Object) {}
func (AIActionWaitRel) End(_ *Object)   {}

// Update uses the strict, wrapping deadline check at GAME.EXE 00544990.
func (AIActionWaitRel) Update(u *Object) {
	s := u.Server()
	ud := u.UpdateDataMonster()
	if s.Frame() > ud.ActionResetFrame+ud.AIStackHead().ArgU32(0) {
		u.MonsterPopAction()
	}
}

func (AIActionWaitRel) Cancel(u *Object) {
	u.MonsterPopAction()
}

type AIActionMorphIntoChest struct{}

func (AIActionMorphIntoChest) Type() ai.ActionType {
	return ai.ACTION_MORPH_INTO_CHEST
}

func (AIActionMorphIntoChest) Start(_ *Object)  {}
func (AIActionMorphIntoChest) End(_ *Object)    {}
func (AIActionMorphIntoChest) Cancel(_ *Object) {}

// Update completes the chest transformation as GAME.EXE 005348D0 does.
func (AIActionMorphIntoChest) Update(u *Object) {
	ud := u.UpdateDataMonster()
	if ud.AnimationFinished != 0 {
		u.MonsterPopAction()
		ud.StatusFlags |= object.MonStatusMorphed
		u.RefreshObjectFriendList_4E8020()
	}
}

type AIActionMorphBackToSelf struct{}

func (AIActionMorphBackToSelf) Type() ai.ActionType {
	return ai.ACTION_MORPH_BACK_TO_SELF
}

func (AIActionMorphBackToSelf) Start(_ *Object)  {}
func (AIActionMorphBackToSelf) End(_ *Object)    {}
func (AIActionMorphBackToSelf) Cancel(_ *Object) {}

// Update restores the mimic's usual form as GAME.EXE 00534910 does.
func (AIActionMorphBackToSelf) Update(u *Object) {
	ud := u.UpdateDataMonster()
	if ud.AnimationFinished != 0 {
		u.MonsterPopAction()
		ud.StatusFlags &^= object.MonStatusMorphed
		u.RefreshObjectFriendList_4E8020()
	}
}

type AIActionDropObj struct{}

func (AIActionDropObj) Type() ai.ActionType {
	return ai.ACTION_DROP_OBJECT
}
func (AIActionDropObj) Start(_ *Object) {}

// Update is the empty action callback at GAME.EXE 00544C20.
func (AIActionDropObj) Update(_ *Object) {}
func (AIActionDropObj) End(_ *Object)    {}
func (AIActionDropObj) Cancel(_ *Object) {}

type AIActionFindObj struct{}

func (AIActionFindObj) Type() ai.ActionType {
	return ai.ACTION_FIND_OBJECT
}
func (AIActionFindObj) Start(_ *Object) {}

// Update is the empty action callback at GAME.EXE 00544C30.
func (AIActionFindObj) Update(_ *Object) {}
func (AIActionFindObj) End(_ *Object)    {}
func (AIActionFindObj) Cancel(_ *Object) {}

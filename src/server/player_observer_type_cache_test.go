package server

import "testing"

func TestObserverTypeCaches752944(t *testing.T) {
	objectTypes := serverObjTypes{
		byID: map[string]*ObjectType{"crown": {ind: 23}},
	}
	objectTypes.fast.ball, objectTypes.fast.crown = 11, 13
	objectTypes.InitObserverGameBallType_752944()
	objectTypes.InitObserverCrownType_752948()
	if gotBall, gotCrown := objectTypes.ObserverGameBallType_752944(), objectTypes.ObserverCrownType_752948(); gotBall != 0 || gotCrown != 23 {
		t.Fatalf("observer cache = ball:%d crown:%d, want 0 and 23", gotBall, gotCrown)
	}

	objectTypes.byID["gameball"] = &ObjectType{ind: 31}
	objectTypes.byID["crown"] = &ObjectType{ind: 41}
	objectTypes.InitObserverGameBallType_752944()
	objectTypes.InitObserverCrownType_752948()
	if gotBall, gotCrown := objectTypes.ObserverGameBallType_752944(), objectTypes.ObserverCrownType_752948(); gotBall != 31 || gotCrown != 23 {
		t.Fatalf("observer caches after retry = ball:%d crown:%d, want 31 and 23", gotBall, gotCrown)
	}
	if objectTypes.GameBallIDCached() != 11 || objectTypes.CrownIDCached() != 13 {
		t.Fatal("initializing observer caches changed the general type caches")
	}
}

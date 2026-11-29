package cfixture

/*
typedef void (*nox_focus_callback)(int);
void sub_42EBB0(unsigned int, nox_focus_callback, int, const char*);

static int nox_focus_fixture_count;
static int nox_focus_fixture_values[4];

static void nox_focus_fixture_callback(int value) {
	if (nox_focus_fixture_count < 4) {
		nox_focus_fixture_values[nox_focus_fixture_count++] = value;
	}
	if (value == 1) {
		sub_42EBB0(1, nox_focus_fixture_callback, 3, "appended");
	}
}

static void nox_focus_fixture_register(void) {
	nox_focus_fixture_count = 0;
	sub_42EBB0(1, nox_focus_fixture_callback, 1, "first");
	sub_42EBB0(1, nox_focus_fixture_callback, 2, "second");
	sub_42EBB0(2, nox_focus_fixture_callback, 4, "unfocused");
}

static int nox_focus_fixture_value(int i) {
	return i >= 0 && i < nox_focus_fixture_count ? nox_focus_fixture_values[i] : 0;
}
*/
import "C"

func RegisterFocusFixture() { C.nox_focus_fixture_register() }

func FocusFixtureValues() (values [4]int) {
	for i := range values {
		values[i] = int(C.nox_focus_fixture_value(C.int(i)))
	}
	return values
}

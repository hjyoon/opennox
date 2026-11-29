#ifndef NOX_STRING_FORMAT_ABI_H
#define NOX_STRING_FORMAT_ABI_H

#include "noxstring.h"

_Static_assert(sizeof(double) == sizeof(uint64_t), "double bit transport width");

typedef struct nox_format_args {
	va_list list;
} nox_format_args;

#if defined(__i386__) || defined(__x86_64__) || defined(__arm__) || defined(__aarch64__) || \
    (defined(__riscv) && __riscv_xlen == 64) || (defined(__loongarch__) && __loongarch_grlen == 64) || \
    (defined(__powerpc64__) && defined(__LITTLE_ENDIAN__) && _CALL_ELF == 2) || defined(__s390x__) || \
    (defined(__mips__) && (_MIPS_SIM == _ABIO32 || _MIPS_SIM == _ABI64))
#define NOX_GO_FORMAT_WORDS
#if (defined(__x86_64__) && !defined(_WIN32)) || defined(__s390x__)
/* A va_list in a function prototype decays to the cursor element pointer. */
typedef __typeof__((*(va_list*)0)[0])* nox_format_list_arg;
#if defined(__s390x__)
_Static_assert(sizeof(va_list) == 32 && _Alignof(va_list) == 8, "IBM Z va_list layout");
#else
_Static_assert(sizeof(va_list) == 24 && _Alignof(va_list) == 8, "SysV AMD64 va_list layout");
#endif
#else
typedef va_list nox_format_list_arg;
#if defined(__aarch64__) && !defined(__APPLE__) && !defined(_WIN32)
_Static_assert(sizeof(va_list) == 32 && _Alignof(va_list) == 8, "AAPCS64 va_list layout");
#else
_Static_assert(sizeof(va_list) == sizeof(void*) &&
	_Alignof(va_list) == _Alignof(void*), "variadic pointer cursor layout");
#endif
#endif
#endif

typedef const char nox_format_byte;
typedef const wchar2_t nox_format_word;

int nox_format_narrow_go(char* out, size_t capacity, nox_format_byte* format, nox_format_args* args);
int nox_format_wide_go(wchar2_t* out, size_t capacity, nox_format_word* format, nox_format_args* args);
void nox_format_bounded_wide_go(wchar2_t* out, size_t capacity, nox_format_word* format, nox_format_args* args);

void nox_format_wide_number_abi(wchar2_t* out, size_t capacity, const wchar2_t* format, int value);
void nox_format_wide_strings_abi(wchar2_t* out, size_t capacity, const wchar2_t* format,
                               const wchar2_t* first, const wchar2_t* second);

#ifndef NOX_GO_FORMAT_WORDS
int nox_format_arg_int(nox_format_args* args);
unsigned int nox_format_arg_uint(nox_format_args* args);
const char* nox_format_arg_narrow(nox_format_args* args);
const wchar2_t* nox_format_arg_wide(nox_format_args* args);
uint64_t nox_format_arg_double_bits(nox_format_args* args);
#endif
void nox_format_fixed_bits(uint64_t bits, char* out, size_t capacity, int precision);
void nox_format_host_narrow(nox_format_args* args, char* out, size_t capacity, const char* format);
void nox_format_abort(int code);

#endif

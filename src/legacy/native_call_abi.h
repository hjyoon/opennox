#ifndef OPENNOX_NATIVE_CALL_ABI_H
#define OPENNOX_NATIVE_CALL_ABI_H

#if defined(NOX_NATIVE_CALL_FALLBACK)
#define NOX_NATIVE_CALL(result, name, target, params, body) result name params { body }
#elif defined(__i386__) || defined(__x86_64__) || defined(__arm__) || defined(__aarch64__) || \
    (defined(__riscv) && __riscv_xlen == 64) || (defined(__loongarch__) && __loongarch_grlen == 64) || \
    (defined(__powerpc64__) && defined(__LITTLE_ENDIAN__) && _CALL_ELF == 2) || defined(__s390x__) || \
    (defined(__mips__) && (_MIPS_SIM == _ABIO32 || _MIPS_SIM == _ABI64))
#define NOX_NATIVE_CALL_STRING_(value) #value
#define NOX_NATIVE_CALL_STRING(value) NOX_NATIVE_CALL_STRING_(value)
#define NOX_NATIVE_CALL(result, name, target, params, body) \
    result name params __asm__(NOX_NATIVE_CALL_STRING(__USER_LABEL_PREFIX__) #target);
#else
#define NOX_NATIVE_CALL(result, name, target, params, body) result name params;
#endif

#endif

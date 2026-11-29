#ifndef OPENNOX_NATIVE_CALL_ABI_H
#define OPENNOX_NATIVE_CALL_ABI_H

#define NOX_NATIVE_CALL_STRING_(value) #value
#define NOX_NATIVE_CALL_STRING(value) NOX_NATIVE_CALL_STRING_(value)
#define NOX_NATIVE_CALL(result, name, target, params) \
    result name params __asm__(NOX_NATIVE_CALL_STRING(__USER_LABEL_PREFIX__) #target);

#endif

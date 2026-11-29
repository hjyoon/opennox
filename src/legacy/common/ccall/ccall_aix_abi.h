#ifndef OPENNOX_CCALL_AIX_ABI_H
#define OPENNOX_CCALL_AIX_ABI_H

.toc

#define NOX_AIX_CODE_LABEL(name) .name

// XCOFF exposes a descriptor to C, and a separate entry for direct calls.
#define NOX_AIX_ENTRY(name) \
    .globl name[DS]; \
    .globl NOX_AIX_CODE_LABEL(name); \
    .csect name[DS],3; \
name: \
    .llong NOX_AIX_CODE_LABEL(name),TOC[TC0],0; \
    .csect .text[PR],2; \
NOX_AIX_CODE_LABEL(name):

#define NOX_AIX_ARGS_0
#define NOX_AIX_ARGS_1 mr 3,4;
#define NOX_AIX_ARGS_2 NOX_AIX_ARGS_1 mr 4,5;
#define NOX_AIX_ARGS_3 NOX_AIX_ARGS_2 mr 5,6;
#define NOX_AIX_ARGS_4 NOX_AIX_ARGS_3 mr 6,7;
#define NOX_AIX_ARGS_5 NOX_AIX_ARGS_4 mr 7,8;
#define NOX_AIX_ARGS_6 NOX_AIX_ARGS_5 mr 8,9;
#define NOX_AIX_ARGS(count) NOX_AIX_ARGS_##count

// Traceback records a back chain, saved LR, and register-only arguments.
#define NOX_AIX_TRACEBACK(name, count) \
L..name##_traceback: \
    .long 0; \
    .byte 0,0,0x20,0x41,0x80,0,(count)+1,0; \
    .long 0; \
    .long L..name##_traceback-NOX_AIX_CODE_LABEL(name); \
    .short L..name##_end-L..name##_start-1; \
L..name##_start: \
    .string #name; \
L..name##_end: \
    .align 2

// Preserve the link register and the caller's TOC. The function descriptor
// supplies the callback's entry, TOC, and environment register.
#define NOX_AIX_CCALL(name, count) \
    NOX_AIX_ENTRY(name) \
    mflr 0; \
    stdu 1,-112(1); \
    std 0,128(1); \
    std 2,40(1); \
    ld 12,0(3); \
    ld 2,8(3); \
    ld 11,16(3); \
    mtctr 12; \
    NOX_AIX_ARGS(count) \
    bctrl; \
    ld 2,40(1); \
    addi 1,1,112; \
    ld 0,16(1); \
    mtlr 0; \
    blr; \
    NOX_AIX_TRACEBACK(name, count)

#endif

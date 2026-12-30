#!/usr/bin/env python3
"""Find potential GAME.EXE function entries from verified original code and data."""
import argparse
from bisect import bisect_left, bisect_right
from collections import defaultdict, deque
from dataclasses import dataclass
from functools import lru_cache
import hashlib
import json
from pathlib import Path
import struct

from capstone import Cs, CS_AC_WRITE, CS_ARCH_X86, CS_MODE_32, CS_GRP_CALL, CS_GRP_JUMP, CS_GRP_RET
from capstone.x86_const import X86_OP_IMM, X86_OP_MEM, X86_OP_REG, X86_REG_EAX, X86_REG_EBP, X86_REG_EBX, X86_REG_ECX, X86_REG_EDI, X86_REG_EDX, X86_REG_ESI, X86_REG_ESP

# Zero-based cdecl callback arguments for window loaders and setters.
WINDOW_CALLBACK_ARGUMENTS = {
    0x4601F0: (5, 6),  # Quickbar row event and draw procedures
    0x46B070: (1,),
    0x46B2C0: (1,),
    0x46B300: (1,),
    0x46B340: (1,),
    0x46B430: (1, 2, 3),
    0x4A0AD0: (1,),  # Window definition root procedure
}
# RegisterClassExA receives the WNDCLASSEX whose procedure this window stores.
REGISTER_CLASS_EX_A_SLOT = 0x5812E4
WINDOW_CLASS_PROCEDURE_STORES = {
    0x401EC6: (0x401E63, "d3618be1eca7ad53633bb10a0e05732850381170f079c05a4d3c5769521aacc0"),
}
CRT_FUNCTION_RANGE = 0x40382A
CRT_SEH3_HANDLER = 0x40256C
CRT_CPP_FRAME_HANDLER = 0x56653A
CRT_REGISTER_EXCEPTION_FRAME = 0x57F9B8
CRT_THROW_CPP_EXCEPTION = 0x57F9D7
CRT_THROW_DESCRIPTOR_PUSH = {0x57F374: 0x57F367, 0x57F5A0: 0x57F593}
CONSOLE_COMMAND_ROOT = 0x59EC58
# The tokenizer passes the root table to the dispatcher. The dispatcher
# advances by 24 bytes and uses +0x10 for submenus and +0x14 for callbacks.
CONSOLE_COMMAND_PROOF_WINDOWS = {
    0x443DE6: (13, "90ca95915397bed089d180add9b033ddf4ee218045a6d197f21d35b39b7cbd09"),
    0x443A9E: (9, "3f7262428257d55b15b34983c6ce3e206f0be19e059415b7bea11e19032989fd"),
    0x443B5D: (70, "18dea724ee2c42f0d6fb97076384408a4772d81d3d624adfb9b9bb67c85a1663"),
}
MENU_SLIDE_ANIMATION = 0x43C5B0
# Constructor call through callback assignment, with the two reviewed stores
# to the animation's start-out and done-out fields.
MENU_ANIMATION_CALLBACK_WINDOWS = {
    0x437AD8: (0x437B13, "df788b785d016ee5e23977160a3871c15a3018fd01d02b864b6aa8aa0bb8f5cd", (0x437AFF, 0x437B0C)),
    0x4476AE: (0x4476E7, "d8ff93ba8b4c9ff40282764bc2cc89ee58dd996bfa1108f5b8c4224539154e22", (0x4476CD, 0x4476E0)),
    0x44A5F3: (0x44A635, "07119ef433474c82e3dc43d60e462291db02c6d3bfda63304eb4bbb535978698", (0x44A61C, 0x44A62E)),
    0x4A1C6C: (0x4A1CA1, "e5ae890bb68d2f9cc4e43dc239974a5bed95c516c59eb94cad11800074ea4991", (0x4A1C8D, 0x4A1C9A)),
    0x4A48A5: (0x4A48DC, "68cce1410659d5f541efd57d625de064dad63fabc7776149e8e32b759de64155", (0x4A48C8, 0x4A48D5)),
    0x4A4E1E: (0x4A4E56, "6866bf7b307607fd09e7d5691f11454caf5fdbbb06d54a2ed2aab2cbc6398fbc", (0x4A4E42, 0x4A4E4F)),
    0x4A5D58: (0x4A5D8C, "df8181e4ad406160593fcebe2dbe605542f6d3a6e5f402c6920c4a7e0c310cce", (0x4A5D78, 0x4A5D85)),
    0x4AA302: (0x4AA33A, "6cd4f874f10f6b99e8279c636b9faad1d947cba7709e3e4ae50a989c49caa2b3", (0x4AA326, 0x4AA333)),
    0x4AA715: (0x4AA74C, "781a29e6a76c6f702fa451b8a9f8106c29a9ed89279ea7832090deaf91c04fed", (0x4AA739, 0x4AA745)),
    0x4CB8CA: (0x4CB901, "5c0021fed8b8217a51e5e00427d544faf64dae7d1ef6fb625231ce6343c62874", (0x4CB8ED, 0x4CB8FA)),
}
# The main menu installs its movie callback in the animation completion
# field. The spellbook installs its page callbacks through its image data.
UI_ANIMATION_CALLBACK_STORES = {
    0x4AABE0: (0x4AACE6, 0x4AACFA, "61e60b334221ff3948cdb70a3fbd50f89bafe2f5e37911671dba4a541b5169b7",
               ((0x4AACE6, 0x38), (0x4AACF3, 0x34))),
    0x4A1DC0: (0x4A2163, 0x4A2174, "2610dbccae1168373ea986e2cd0ba5d8792d9e42d98f08a7f98bf09ad3aa6888",
               ((0x4A216D, 0x34),)),
    0x45B930: (0x45B943, 0x45B975, "417623415fab206837f006c35236e98bf0325debd89f65bd30065181d667e8a4",
               ((0x45B95F, 0), (0x45B96F, 0))),
}
# The client connection initializes the receiver in the stream options.
CLIENT_STREAM_CALLBACK_STORES = {
    0x43C7B0: (0x43C7F5, 0x43C807, "c63acb46b97dd93a18840f8950913f1fbbc363738f37100d617cc3bf6a5f87d2",
               ((0x43C7F9, 0x34),)),
}
GAME_STREAM_CALLBACK_SETUP = (0x553000, 0x5531BB, "bfd8953b6eae5854839e208326a6e79979b62091f710a2374fcf3868657622d0")
GAME_STREAM_CALLBACK_FIELDS = {
    0x8C: (0x20, 0x553D60, "writable_buffer", "capacity"),
    0x90: (0x24, 0x553D70, "message", "length"),
}
GAME_STREAM_CALLBACK_WINDOWS = {
    (0x551EB0, 0x551F81, "edd9d205b3f2781b4ab959201a75ebdd3742519798f1769ce37c1e49e8736baa"): (
        (0x551F6B, X86_REG_EDX, 0x90, "deliver_client_accept"),
    ),
    (0x5528B0, 0x552A73, "951735d837b12ff98658c02530925e176a11b2b3f49c7f96800ff0ed944bc7c2"): (
        (0x5529AC, X86_REG_ESI, 0x8C, "poll_game_stream_send_buffer"),
    ),
    (0x552A80, 0x552E6F, "ed8f43e1d0f21bcdd6613d1141cc89aba8637776482c33800d5adc3fa3dd30ce"): (
        (0x552DB2, X86_REG_EBP, 0x90, "notify_receive_sequence"),
        (0x552E0D, X86_REG_EBP, 0x90, "deliver_game_stream_payload"),
    ),
    (0x553210, 0x553CA2, "91ce2f6ebc410af01824cb5d1896eb18d5da4418aa6d364bbdffb2989de07fa0"): (
        (0x553338, X86_REG_EBX, 0x90, "notify_accept_sequence"),
        (0x553371, X86_REG_EBX, 0x90, "notify_client_ping"),
        (0x5533FA, X86_REG_EBX, 0x90, "deliver_round_trip_measurement"),
        (0x553507, X86_REG_EBX, 0x90, "deliver_peer_transfer_speed"),
        (0x553522, X86_REG_EBX, 0x90, "deliver_stream_transfer_speed"),
        (0x553C14, X86_REG_EBX, 0x90, "deliver_client_close_acknowledgment"),
        (0x553C85, X86_REG_EBX, 0x90, "deliver_server_close_acknowledgment"),
    ),
}
LOBBY_DISCOVERY_RECEIVE_WINDOW = (0x554D70, 0x554FBD, "0f3bff4be3186af06cad0bd937e0ce0573ca6e6e8b59d0a6945aef72d1772142")
LOBBY_DISCOVERY_CALLBACK_SETTER = (0x555000, 0x55500A, "86a31631d6b94d2ab2112d416d74e6335f1a034b1bee1cae901b21394bfba474")
# The seven initializers assign the draw callback at +0x18 in a fade slot.
# The layer loop at 0044DA28 calls that field with the slot as its argument.
SCREEN_FADE_DRAW_STORES = {
    0x44DA60: (0x44DAAC, "d69c473f4320e033e30c27a2e1be7838802912ef97d78457052b1edfb94dcc94",
               ((0x44DA9F, 0x18),)),
    0x44DAB0: (0x44DB24, "a41181071df60ca9054a457060b80746c38d6ca3b50f3a798b4f5b92d3bd7a8a",
               ((0x44DB0C, 0x18),)),
    0x44DB30: (0x44DB9A, "fbae68fc0fcac9e4fc8290461f439fb8ffccf55ade348393aca0de0431a039ab",
               ((0x44DB7A, 0x18),)),
    0x44DBA0: (0x44DBF0, "0f5ffb98ca939d0573c3f3a99b1d45e8be9e0fe25b0fd6da971d832b39500328",
               ((0x44DBD8, 0x18),)),
    0x44DBF0: (0x44DC40, "15e25cfd887753fd37b28362feee4117e11a25afc97d9ff24ef3b410b99e4009",
               ((0x44DC28, 0x18),)),
    0x44DC40: (0x44DC9D, "2e469599ceb369bc6103d913592283a44c93f9fe62ac97fcd0b7af48f87d7fe2",
               ((0x44DC8C, 0x18),)),
    0x44DCA0: (0x44DD00, "5b15e9290d94a2382f0df9812a18292c9de9984cc0d2fd4a4c0a5e1b29bfee7c",
               ((0x44DCEF, 0x18),)),
}
# The stock spell selector has one shared immediate-effect call and
# duration branches that push three optional lifecycle callbacks.
SPELL_ACCEPT_START = 0x4FD400
SPELL_ACCEPT_END = 0x4FDA45
SPELL_ACCEPT_HASH = "4146a8bb983a3fce043dfeb5533bcb9ac13725384350f4fe3d2c864bb19a55d9"
SPELL_ACCEPT_SWITCH = 0x4FD4A9
SPELL_ACCEPT_JUMP_TABLE = 0x4FDA48
SPELL_ACCEPT_INSTANT_SETUP = 0x4FDA0B
SPELL_ACCEPT_INSTANT_CALL = 0x4FDA19
SPELL_ACCEPT_SELECTOR_WINDOW = (0x4FDB80, 0x4FDC05, "29e6ac720668f4598a993a725793aa99ee5e64f106aaa9a615d190d1916c40c6")
SPELL_DURATION_CREATE_WINDOW = (0x4FEBA0, 0x4FED32, "a790460045298688a24abfb1085d9ab19106d117fc13d2d1d47c15cb41059185")
# The constructor stores the eighth and ninth arguments in the live record.
# The processor and destructor reload the appropriate field before calling it.
SPELL_DURATION_RECORD_CALLBACKS = {
    (0x4FEEF0, 0x4FEF8A, "d28336731bb5a5c21864c72d600564bae0bfa10acc3e3167ea7ed3390364be0f"): (
        0x4FEF6D, 0x4FEF65, 0x60, 0x4FECB0, 7, "update_duration_spell",
    ),
    (0x4FEDA0, 0x4FEDFD, "dc17d7b9d2565ed5adb14248425fdc726c82ade9d47bf4417461455f34d46c56"): (
        0x4FEDD0, 0x4FEDC8, 0x64, 0x4FECB3, 8, "destroy_duration_spell",
    ),
}
SPELL_DURATION_CALLBACK_PUSHES = (
    0x4FD4E1, 0x4FD527, 0x4FD53F, 0x4FD544, 0x4FD570, 0x4FD575, 0x4FD57A,
    0x4FD594, 0x4FD599, 0x4FD59E, 0x4FD6DB, 0x4FD6E0, 0x4FD6E5, 0x4FD745,
    0x4FD74A, 0x4FD74F, 0x4FD763, 0x4FD768, 0x4FD76D, 0x4FD79D, 0x4FD7A2,
    0x4FD7A7, 0x4FD7D7, 0x4FD7DC, 0x4FD7F2, 0x4FD7F7, 0x4FD81B, 0x4FD820,
    0x4FD846, 0x4FD84B, 0x4FD85F, 0x4FD864, 0x4FD869, 0x4FD88B, 0x4FD890,
    0x4FD895, 0x4FD8B9, 0x4FD8BE, 0x4FD8C3, 0x4FD8E7, 0x4FD8EC, 0x4FD8F1,
    0x4FD91F, 0x4FD924, 0x4FD929, 0x4FD949, 0x4FD950, 0x4FD974, 0x4FD9BB,
    0x4FD9C0, 0x4FD9C5, 0x4FD9E1, 0x4FD9E6,
)
# Stock audio setup installs the voice refill and completion procedures.
AUDIO_VOICE_CALLBACK_WINDOWS = {
    0x452580: (0x45263A,
               "dca7465782577559404a95373fa378784fabd42a4653d4f21bc51de638e50d7f",
               ((0x452610, 0x8C), (0x452620, 0x90), (0x452630, 0x94))),
    0x4BD7C0: (0x4BD7EB, "190c4453acb66acf323d26e4108af5a37d079be26a832d602f2035cba874ef55",
               ((0x4BD7CC, 0x114), (0x4BD7D7, 0x118), (0x4BD7E1, 0x11C))),
}
AUDIO_CONTEXT_CALLBACK_WINDOWS = {
    0x4871C0: (0x487250, "43ae520c55c13ae8afac718d2222e52c97e89e779e6c47282f200a0f1efa1b17",
               ((0x487246, 0xD8),)),
}
# The startup routine registers the Miles descriptor. A device stores that
# descriptor, and copies the voice method table into its playback contexts.
AUDIO_DRIVER_DISPATCH_WINDOWS = (
    (0x4311F0, 0x43126E, "444c0bbfe10820da3e50d4cfbffc7f620890f5e957eda0f81b678c8573f9fc2c"),
    (0x486FA0, 0x486FDF, "ccea759e45cd22eac70a17bb7390d1cd5958473b905d56e6b23d2de2b962846c"),
    (0x486FE0, 0x48702C, "f07ae6118e4cbf2c76b82f995258eb35eaa0aa8daf1ba7579dcce927bcbbf599"),
    (0x487030, 0x48704E, "034937b25e9b84a7a165d6d39aed57b483e5e894bce742f172697acab28e61a3"),
    (0x4871C0, 0x4872B1, "9d0627ac0447b5dc608eb30bb002b5d3542012f27b5c3044935f7fc71936b859"),
    (0x4872C0, 0x487305, "ba5d2ffd803812d117ee84db5a5bf1e083ecec7412ffa8aa9b0761f91bacf039"),
    (0x4873C0, 0x487588, "bcdd46221ba56474fc421ac05e292a57ba309e980879fd3f0c94cd007df21bce"),
    (0x4BD720, 0x4BD798, "b906fa4bec49554825e725548f90b9d2dc15b0b71b37e1488ce748f0858a7a8d"),
    (0x4BD7A0, 0x4BD7BA, "3e4514b022558b17c9d8978433cc0b007ccdb7ab1705981e54f2f0a7e57ed500"),
    (0x4BD940, 0x4BD9A6, "4409fa6907d4f23b225997b9482a4c1b5e2200752f5107e601b65437d6df3ddf"),
    (0x4BDA80, 0x4BDAB4, "203da3662d09b3b39f1378762e9223a3e9f5728e07b326183103b3b59004a818"),
    (0x4BDAC0, 0x4BDAEB, "1a24967db75e752f1d774bb22dba46b931fef108d54a0e1fbe2cc39ca5839c98"),
    (0x4BDAF0, 0x4BDB1C, "fa72dc0f92b167ab31a8fcaa0dfa7cd62a483c056c78b589d29be561ee8bc8e3"),
    (0x4BDB40, 0x4BDB8E, "22a70a4682c953094830d7b7df7aadf48e15efebdf6d8aaf4aadd3d5f29b9530"),
    (0x59DF00, 0x59DF54, "db23366b02b3dbcf3a4b7466d6ce8bff55af3e6f14310d99a84c08dd343ded6a"),
)
AUDIO_DRIVER_DISPATCHES = {
    0x59DF28: {
        0x48700B: ("device_create", 0x14),
        0x487039: ("device_destroy", 0x18),
        0x48728C: ("context_open", 0x1C),
        0x4872D4: ("context_close", 0x20),
    },
    0x59DF00: {
        0x48754C: ("voice_apply_mix", 0x20),
        0x4BD777: ("voice_create", 0x04),
        0x4BD7AC: ("voice_destroy", 0x08),
        0x4BD99C: ("voice_restart", 0x24),
        0x4BDA92: ("voice_stop", 0x10),
        0x4BDADA: ("voice_pause", 0x14),
        0x4BDB02: ("voice_resume", 0x18),
        0x4BDB79: ("voice_start", 0x0C),
    },
}
AUDIO_OBJECT_CALLBACK_DISPATCH_WINDOWS = (
    (0x43EDB0, 0x43EDDF, "a66a305e890a9f715f4793f91bf47dee4ee9273edebfa21b9745b773922237ad"),
    (0x43EE00, 0x43EFC8, "bb048ebccbb3c4ed2076c559352a490087f1f6db12a0827d727d42f325c375a4"),
    (0x43EFD0, 0x43F004, "fdfc5886c7166b6d88f5a7c8548b5f03c543ff283d39120d0c570c338dcc2d19"),
    (0x452580, 0x45263A, AUDIO_VOICE_CALLBACK_WINDOWS[0x452580][1]),
    (0x486EF0, 0x486F2A, "5aa9a5926d7790d00f77bef5c5f22f931bed09cf5b5155bffd196a6836a925a1"),
    (0x4871C0, 0x487250, AUDIO_CONTEXT_CALLBACK_WINDOWS[0x4871C0][1]),
    (0x487A60, 0x487A6F, "7fc29cae82bebe0d129a8f2301e3950975d6cdb307f21a376e59ad9f518d6e6a"),
    (0x4BD7C0, 0x4BD7EB, AUDIO_VOICE_CALLBACK_WINDOWS[0x4BD7C0][1]),
    (0x4BD8C0, 0x4BD936, "d3821f3a48ea5a9ab9428b2f9738e558bbcaa3b6604853232bdb8ca1a524e571"),
    (0x4BD940, 0x4BD9A6, "4409fa6907d4f23b225997b9482a4c1b5e2200752f5107e601b65437d6df3ddf"),
    (0x4BD9B0, 0x4BD9F3, "274d17888cf9b9774927bb11c5c01d25f4f00bb49224b6e8600ae8cfb3b6c1c9"),
    (0x4BDA80, 0x4BDAB4, "203da3662d09b3b39f1378762e9223a3e9f5728e07b326183103b3b59004a818"),
)
# Kind, object offset, register load when used, and the stock installation
# instruction when the default target can be named.
AUDIO_OBJECT_CALLBACK_DISPATCHES = {
    0x43EDCB: ("voice_finish", 0x11C, None, 0x4BD7E1),
    0x43EE71: ("voice_refill", 0x114, None, 0x4BD7CC),
    0x43EE85: ("voice_restart", 0x118, None, 0x4BD7D7),
    0x43EFF0: ("voice_finish", 0x11C, None, 0x4BD7E1),
    0x486F18: ("context_refresh", 0xD8, None, 0x487246),
    0x487A65: ("context_refresh", 0xD8, None, 0x487246),
    0x4BD8D3: ("voice_on_refill", 0x88, 0x4BD8C8, None),
    0x4BD986: ("voice_on_restart", 0x8C, 0x4BD978, 0x452610),
    0x4BD9E8: ("voice_on_end", 0x90, 0x4BD9DA, 0x452620),
    0x4BDAA3: ("voice_on_stop", 0x94, 0x4BDA98, 0x452630),
}
AUDIO_DIAGNOSTIC_WINDOW = (0x487A70, 0x487BB1, "6679deef308cc86a5b1c29379d5fa68279cc8b646d56979e70e48e323715f351")
AUDIO_DIAGNOSTIC_CALLBACK_CALLS = (0x487A85, 0x487AB2, 0x487ADD, 0x487AF3, 0x487B85, 0x487BA2)
# The default particle constructor installs draw, update, and expiration
# procedures in a newly allocated slot. The body also covers the failure exit.
PARTICLE_DEFAULT_CALLBACK_WINDOWS = {
    0x4AF990: (0x4AFA33, "a5a11109c3ba1553905b9825ab0b0fe9d9a7796d6df6ba8aa6b2e6d5ffd0b110",
               ((0x4AFA16, 0x80), (0x4AFA20, 0x7C), (0x4AFA27, 0x84))),
}
# The window setters and constructor install zero-return defaults for
# omitted input and message procedures at PE32 offsets 0x174 and 0x178.
WINDOW_DEFAULT_CALLBACK_WINDOWS = {
    0x46B2C0: (0x46B2EC, "09ad956fd01c9ba52bbb769e0cc55500eb80a7b8b2addda4d7eb4ec8583adfe1",
               ((0x46B2DF, 0x178),)),
    0x46B300: (0x46B32C, "72592d7a20d7d2cec730d05a5e102376632fa11b8fcd926aef254b37092076c2",
               ((0x46B31F, 0x174),)),
    0x46B430: (0x46B490, "5b7319fc931eb67613bb2b452c7931e6ba05b3bc4575492a1c120bf029ccb107",
               ((0x46B44E, 0x174),)),
    0x46C3E0: (0x46C4D4, "2bae44f54753730ec0cf60fb15d1c5a776bd3c9bf9a513160473729b32971e5f",
               ((0x46C490, 0x174), (0x46C4B3, 0x178))),
}
VQA_DECODER_OPEN = 0x55A7B0
VQA_DECODER_SETUP = 0x55FC50
VQA_MOVIE_INITIALIZE = 0x557C70
VQA_SET_FRAME_CALLBACKS = 0x55B430
VQA_OPEN_AUDIO_OUTPUT = 0x561430
SET_WINDOW_LONG_A_SLOT = 0x5812A4
TIME_SET_EVENT_SLOT = 0x581314
# Zero-based callback arguments in the verified GAME.EXE Miles import slots.
MILES_CALLBACK_ARGUMENTS = {
    0x5813AC: (1,),  # AIL_register_EOS_callback
    0x5813B0: (1,),  # AIL_register_EOB_callback
    0x581424: (0,),  # AIL_register_timer
}
GWL_WNDPROC = 0xFFFFFFFC
WINDOWS_IME_SUBCLASS = 0x573A68
WINDOWS_IME_PROCEDURE_INSTALLATION = (0x57366C, 0x57381A, "bf0372d85bbf8fc101d586034b708ad0f4e81bd146794c15a531abf7d7b3df88")
WINDOWS_IME_PROCEDURE_DISPATCHES = {
    (0x5727AC, 0x5728C1, "96743c995397d724fa4e254f8dafaa1ea6819bc882e500dc982f62ccded47a5d"): (
        0x57287A, X86_REG_ECX, "forward_converted_ime_character", True,
    ),
    (0x5728C1, 0x572A06, "606fdf57f84c1164f8463299af1086145ee322240222fd65e9ed8ba4baa5b1c2"): (
        0x5729B7, X86_REG_ECX, "forward_converted_dbcs_pair", True,
    ),
    (0x572E05, 0x57304B, "aac00bf071fc50ce336db8486657943b3ad5bb9df3bad77bbf19741f368d057c"): (
        0x57300F, X86_REG_EAX, "forward_unhandled_ime_window_message", False,
    ),
}
VQA_FRAME_CALLBACK_OFFSETS = {0x77C, 0x780, 0x784, 0x788}
# The movie initializer saves four stack arguments as source lock, unlock,
# frame presentation, and source row-padding callbacks.
VQA_SURFACE_CALLBACK_ARGUMENTS = (2, 3, 4, 5)
VQA_MOVIE_SURFACE_SETUP_CALL = 0x555CEB
VQA_MOVIE_SURFACE_PUSHES = {2: 0x555CE2, 3: 0x555CDD, 4: 0x555CD8, 5: 0x555CD3}
# The constructor stores the four arguments at +0x604, +0x608, +0x60C,
# and +0x00. These bodies cover allocation, installation, and the paths
# that pass that movie state to the four indirect branches below.
VQA_MOVIE_SURFACE_WINDOWS = {
    0x555C40: (0x556007, "633c15fdcf0cf51e500b7e91de20363d8c307f4ad036b9db174750b0c4f2d09d"),
    VQA_MOVIE_INITIALIZE: (0x557F48, "7f509704024a205cab828ea79442a67cd31f72cd9fa8ca08bfa2520dd5183612"),
    0x558370: (0x55869E, "31f6c6eb4ed9cb1df9541d94cd5f13ae45681dfaa3b06c6c0d5cb2438bb1db37"),
    0x558A20: (0x558A82, "c28285d52e88dba22c792b704e9f31485cc7721046343011b8a49f5ef46a3a05"),
}
VQA_MOVIE_SURFACE_BRANCHES = {
    0x5584B7: ("call", "esi", 0x000, 5),
    0x558527: ("call", "esi", 0x60C, 4),
    0x558800: ("jmp", "ecx", 0x604, 2),
    0x558810: ("jmp", "ecx", 0x608, 3),
}
# CoCreateInstance fills these slots during Westwood service initialization.
# The last vtable slot for each interface comes from the stock WOLAPI type library.
WESTWOOD_COM_OBJECTS = {
    0x5D57D0: ("IChat", 0x108),
    0x5D585C: ("IDownload", 0x14),
    0x5D7060: ("INetUtil", 0x34),
}
# Both helpers query IID_IConnectionPointContainer on the service and
# use the returned container to find the supplied outgoing interface.
WESTWOOD_CONNECTION_POINT_WINDOWS = (
    (0x40E260, 0x40E313, "97a4ce08efe6e257bfbf5be22ddb475458a4e5eecde67ae62f6897eeb3c610cd"),
    (0x40E320, 0x40E3CE, "9360756a726ed1b7c4663d2019af6f669d6034629b61951d083d6684f69d8dfc"),
    (0x583FE0, 0x583FF0, "899179b9bba298e4bd2a35c7f0c63660430282351f6f61fdde1e991b3c990f8a"),
)
WESTWOOD_CONNECTION_POINT_METHOD_CALLS = {
    "IUnknown": {
        0x00: ("QueryInterface", (0x40E29E, 0x40E35E)),
    },
    "IConnectionPointContainer": {
        0x08: ("Release", (0x40E2FB, 0x40E3B6)),
        0x10: ("FindConnectionPoint", (0x40E2B7, 0x40E377)),
    },
    "IConnectionPoint": {
        0x08: ("Release", (0x40E2E5, 0x40E3A0)),
        0x14: ("Advise", (0x40E2D1,)),
        0x18: ("Unadvise", (0x40E38C,)),
    },
}
WESTWOOD_SERVICE_START_WINDOW = (0x40CE60, 0x40D0EB, "e60cd95287bc773e0553132a721ce5cce48351e2ff10abe124537f10fc8b810f")
WESTWOOD_SERVICE_STOP_WINDOW = (0x40D0F0, 0x40D24B, "e17dbe3bdc6803deb97ba2e9491b3faa112e702740a085a0db79391521b9f0fb")
WESTWOOD_SERVICE_METHOD_WINDOWS = (
    WESTWOOD_SERVICE_START_WINDOW,
    WESTWOOD_SERVICE_STOP_WINDOW,
    (0x40E3D0, 0x40E3DD, "75d77bd0a3a4afb5d4a2bf6084d52171f3e5b72dcc4a78108c73cb70fde0c354"),
)
WESTWOOD_SERVICE_METHOD_CALLS = {
    "IChat": {0xA4: ("SetRegistryPathOption", (0x40D0AF,))},
    "IUnknown": {0x08: ("Release", (0x40D19C, 0x40E3D9))},
}
# These optional records start empty in the stock service initializer.
# The module array has a version-dependent stride. The shutdown list
# stores its argument beside the callback and its successor at +8.
WESTWOOD_SERVICE_CALLBACKS = {
    WESTWOOD_SERVICE_START_WINDOW: (
        (0x40CF5B, 0x5D57E8, 0x20, "enable_service_module"),
    ),
    WESTWOOD_SERVICE_STOP_WINDOW: (
        (0x40D1A8, 0x5D57E8, 0x20, "disable_service_module"),
        (0x40D1E9, 0x5D5858, 0x00, "dispose_service_cleanup_record"),
    ),
}
# Each stock sink interface map contains one simple interface entry and
# a zero terminator. The custom query callback arm is inactive in all three.
WESTWOOD_EVENT_SINK_INTERFACE_MAP = (
    0x582B28, 0x582B70, "855f202c55cadb5bb68add7d7e7696837cb5accd867ba6ade5b3637e04d90fe2",
)
WESTWOOD_EVENT_SINK_WINDOWS = (
    (0x40E4F0, 0x40E5E3, "2b5f8d855d5f49cdfa797c92d23f2485da962d739f3a6e051ab2cdc45d6671c4"),
    (0x40E6C0, 0x40E7B3, "a96ac860e7da2e236df62bfcf49703d0c2b50e60d6831649cb47e2b90ed6a77d"),
    (0x40E890, 0x40E983, "3f0a40c7856d0add4a5ffb93eaa6c5dc7d8b5a5977f35ee59978b0cb91e32c54"),
    WESTWOOD_EVENT_SINK_INTERFACE_MAP,
    (0x58D4F0, 0x58D520, "f65776278859034e685e6da6594fc0ec6f4dd2102c7f2e4248c5cb720959a3ce"),
)
WESTWOOD_EVENT_SINK_METHOD_CALLS = {
    "IUnknown": {
        0x04: ("AddRef", (0x40E546, 0x40E5D5, 0x40E716, 0x40E7A5, 0x40E8E6, 0x40E975)),
    },
}
WESTWOOD_EVENT_SINK_QUERY_CALLBACKS = (0x40E5A5, 0x40E775, 0x40E945)
# Source register, displacement, decoder offset, and installed target.
# Open copies the settings to decoder+0x40 and fills empty slots. Movie
# initialization uses EDI for settings and EBP for the enclosing movie state.
VQA_CALLBACK_INSTALLATIONS = {
    VQA_DECODER_OPEN: ("vqa_default_callbacks", {
        0x55A875: ("ebp", 4, 0x44, 0x562770),
        0x55A882: ("ebp", 0, 0x40, 0x562930),
    }),
    VQA_MOVIE_INITIALIZE: ("vqa_movie_callbacks", {
        0x557E30: ("edi", 0, 0x40, 0x558990),
        0x557E38: ("edi", 0, 0x40, 0x558970),
        0x557E40: ("ebp", 0x240, 0x44, 0x5589B0),
        0x557E4A: ("ebp", 0x244, 0x48, 0x558A20),
        0x557E60: ("ebp", 0x24C, 0x50, 0x55A740),
        0x557E6C: ("ebp", 0x24C, 0x50, 0x559C40),
        0x557E88: ("ebp", 0x254, 0x58, 0x559DB0),
    }),
    # Audio operation 1 replaces the clock on the live decoder.
    0x559DB0: ("vqa_movie_callbacks", {
        0x559DCC: ("ecx", 0x50, 0x50, 0x55A740),
    }),
    # The live decoder temporarily reads from its frame cache.
    0x55CB20: ("vqa_frame_cache_callbacks", {
        0x55CD5F: ("esi", 0x40, 0x40, 0x562A90),
    }),
    # Audio operation 2 receives a 16-byte descriptor. The offsets in the
    # report are within that descriptor, before the four call arguments.
    VQA_OPEN_AUDIO_OUTPUT: ("vqa_audio_buffer_callbacks", {
        0x561492: ("esp", 0x1C, 8, 0x561760),
        0x56149A: ("esp", 0x20, 12, 0x5618B0),
    }),
}
# Start of descriptor setup, indirect call, end of call, and hash. The
# audio proof covers the outgoing pointer as well as both callback stores.
VQA_CALLBACK_INSTALLATION_WINDOWS = {
    VQA_OPEN_AUDIO_OUTPUT: (0x561474, 0x5614A2, 0x5614A5, "10458f0fc13ce29f789fb23b518cf8923624c09432d543563158487181287452"),
}
# The three COM sink constructors install these read-only vtables at
# offset zero. Some slots still need names, so discover their references
# independently of the manifest's named-callback table verification.
WESTWOOD_EVENT_SINK_TABLES = {
    0x40E3E0: (0x40E426, 0x582B70, 41, "d0abb8eadc46718b799adf2ce84fcb728a30f2e9905a236bb32f0f888296a34b"),
    0x40E630: (0x40E654, 0x582C14, 8, "67d03fc71d6028e10317fd2b05c8ff2ca442a14e7be609cdfad91877814cfcb6"),
    0x40E800: (0x40E824, 0x582C34, 9, "dee042570d11aa476a3ef57acd46fa2c83afd827599603d22fc0754e06a55a81"),
}
# The three movie output paths converge at one call. The reviewed instruction
# window covers both arguments on every path that reaches the setter.
VQA_PLAYBACK_CALLBACK_WINDOWS = {
    (0x558370, 0x558450): (0x5583A4, 0x558458, "2eb1713f87f999b8cd6d63ba2aba30421be07d154ac3df66a805b14551ff2578", {
        0x5583FC: 0x788,
        0x558401: 0x784,
        0x55840E: 0x788,
        0x558413: 0x784,
        0x55843F: 0x788,
        0x558444: 0x784,
    }),
}
# These bodies use the decoder passed in the first argument for the
# allocator calls through ESI+0x44.
VQA_BUFFER_ALLOCATOR_ROUTINES = {
    0x55E400: (0x55E547, "27085c3a294521bf740312993f848c10ebc27384f1a48186098598de4286ecf7"),
    0x55E5B0: (0x55E814, "43c99c71042d1ac278e917bdb04cd87a5ca861ca72c9a687a2399afba8d82a94"),
    0x55E8B0: (0x55EA58, "acf0cd91c56cc3df43b2bdb9b1c3133aec1c69189018bd81cf566f8ad1209818"),
    0x55EAC0: (0x55EBC4, "916515fedc2d27d3878a54c0f7fea3d1250b6e506c98a149ed206112989f5fb7"),
    0x55ECE0: (0x55EDD0, "cc97eef2bdf19af8b5cadb2ad87b4ea409c2a2e6aab434f48e2183479fafdf6e"),
    0x55EE60: (0x55EFB5, "97c3026f87a5e96a303f84851f47deb79301317351eb6b5af735a9315093eb9b"),
    0x55F020: (0x55F166, "d73ad7a6c0a48776e61b81b3d7758d223b1276d3fc63f859ea92825c28c456b5"),
    0x561980: (0x56211F, "6789beb8f6770241852247cafe95b3bfd4ce77d891693d6f71efd41d02e5e9ef"),
    0x562120: (0x56263F, "6228b16dfb7a4ca7cab6198172b4115a81f50cd990bec822902b80f30fcce3da"),
}
# The stock movie path passes its own settings to the decoder, which
# copies the allocator into its live slot. Check all recorded entry
# references before assigning a fixed target in the shared routines.
VQA_MOVIE_BUFFER_INSTALL = 0x557E40
VQA_MOVIE_DECODER_CALLERS = {
    0x555C40: (0x5554C5,),
    VQA_MOVIE_INITIALIZE: (VQA_MOVIE_SURFACE_SETUP_CALL,),
    0x5581C0: (0x555D3D,),
    0x5586D0: (0x555FB9,),
    VQA_DECODER_OPEN: (0x5581D9,),
    0x55AE50: (0x5586E4, 0x55A910, 0x55A94C, 0x55A96C, 0x55ABE0, 0x55ABF6,
               0x55AC56, 0x55AD4F, 0x55ADD2, 0x55AE28),
}
VQA_MOVIE_BUFFER_CALLERS = {
    **VQA_MOVIE_DECODER_CALLERS,
    0x55E400: (0x55AAC5,),
    0x55E5B0: (0x55AB52,),
    0x55E8B0: (0x55AB3C,),
    0x55EAC0: (0x55E7F8,),
    0x55ECE0: (0x55EA3C,),
    0x55EE60: (0x55AA04,),
    0x55F020: (0x55AADB,),
    0x561980: (0x55AB68,),
    0x562120: (0x55AEC7, 0x561AD9, 0x561C70, 0x561EA5, 0x561F0B, 0x561F77,
               0x561FFD, 0x56204B, 0x5620BE, 0x5620D4),
}
VQA_MOVIE_DECODER_WINDOWS = {
    0x555C40: VQA_MOVIE_SURFACE_WINDOWS[0x555C40],
    VQA_MOVIE_INITIALIZE: VQA_MOVIE_SURFACE_WINDOWS[VQA_MOVIE_INITIALIZE],
    0x5581C0: (0x55822C, "cb0653f09179b1fb0cbf29aa683908a231d087d3ed013996e1105f1168b6105e"),
    0x5586D0: (0x55870A, "03b36863a7edfea5162691c29f371eb3ced4b4001e09c4bc50af2edd69e392e2"),
    VQA_DECODER_OPEN: (0x55AE4D, "9773da71e38704474568c19e0e2948fe7be9f52b22dfb10188072457840e2343"),
    0x55AE50: (0x55AEF0, "7ed9976ec8f79a886c41457cc16064cb0f21bdb101c75c9cc7f1a1fb5343a642"),
}
VQA_PLAYBACK_OPTIONS = 0x83A1DC
VQA_PLAYBACK_OPTIONS_REFERENCES = (0x556292, 0x5562B2)
VQA_MOVIE_STREAM_INSTALL = 0x557E38
# The game sets option 15, while the movie constructor uses option 0 to
# choose whole-file caching. The opening and closing paths use the stream
# slot. Only the frame buffer routine temporarily replaces the live slot.
VQA_MOVIE_STREAM_CALLERS = {
    **VQA_MOVIE_DECODER_CALLERS,
    0x555430: (0x4B04FD,),
    0x556280: (0x5554AE,),
    0x55E3D0: (0x55AB26,),
    0x55E400: (0x55AAC5,),
    0x55E550: (0x55E466,),
    0x55E580: (0x55E526,),
    0x55E5B0: (0x55AB52,),
    0x55E820: (0x55E619,),
    0x55E850: (0x55E6D7,),
    0x55E880: (0x55E792,),
    0x55E8B0: (0x55AB3C,),
    0x55EA60: (0x55E919,),
    0x55EA90: (0x55E9D6,),
    0x55EE60: (0x55AA04,),
    0x55EFC0: (0x55EEC6,),
    0x55EFF0: (0x55EF94,),
    0x55F020: (0x55AADB,),
    0x55F170: (0x55F086,),
    0x55F1A0: (0x55F145,),
    0x55F1D0: (0x55AB7E,),
}
VQA_MOVIE_STREAM_WINDOWS = {
    **VQA_MOVIE_DECODER_WINDOWS,
    0x555430: (0x5554F9, "fb875522882ad4a2e21b5cce276b6d0f0ba84667e92f4abe73717caa93bd0c54"),
    0x556280: (0x556297, "bac5a2db4591991739f2393fd7f15139f84471d132a72fbf7a2f6c5dfc439d7d"),
    0x5562A0: (0x5562BF, "1a9ae573952cc893fde60e2e36e7309019d83607b8a4f85b9bbe0cd8c98fbe7c"),
    0x55CB20: (0x55CDA9, "76c248636095062d5ec509093fdd3d8f63b0f313630e2057804bf2aa46ca9385"),
    0x55E3D0: (0x55F21D, "846be25d6cd5262f81943ed9de6f2da42b9613ca2edea928c588e86266e1e8e4"),
}
VQA_MOVIE_STREAM_CALLS = (
    0x55A893, 0x55A905, 0x55A941, 0x55A98E, 0x55AA2D, 0x55AB11, 0x55ACD3, 0x55AED3,
    0x55E3E6, 0x55E413, 0x55E4D3, 0x55E566, 0x55E596, 0x55E5C4, 0x55E682, 0x55E73D,
    0x55E836, 0x55E866, 0x55E896, 0x55E8C4, 0x55E981, 0x55EA76, 0x55EAA6, 0x55EE73,
    0x55EF41, 0x55EFD6, 0x55F006, 0x55F033, 0x55F0F2, 0x55F186, 0x55F1B6, 0x55F1EB, 0x55F209,
)
# Only movie mode 1 gives the decoder its frame cache flag. The stock
# executable reads this zero-filled mode value without setting it.
VQA_MOVIE_FRAME_CACHE_MODE = 0x83A1D8
VQA_MOVIE_FRAME_CACHE_MODE_REFERENCES = (0x555C83, 0x555F14, 0x555F4F, 0x555F8C)
VQA_MOVIE_FRAME_STREAM_CALLERS = {
    0x558230: (0x555F39,),
    0x558260: (0x555F48,),
    0x5582C0: (0x555F61,),
    0x558370: (0x555F7A,),
    0x5586A0: (0x558605,),
    0x558710: (0x555FA0,),
    0x55AEF0: (0x5584F6, 0x5586B8),
    0x55B2D0: (0x5582DA, 0x55B7F1),
    0x55B690: (0x55824A, 0x55ADAD),
    0x55B710: (0x5582A1, 0x55ADC5, 0x55B6E8),
    0x55CB20: (0x55B01D, 0x55D705, 0x55DA5A, 0x55DEFD, 0x55DFCD, 0x55E0E7),
    0x55CDB0: (0x55CD8A,),
    0x55D6F0: (0x55AE1B, 0x55B3E7),
    0x55D770: (0x55D564,),
    0x55D830: (0x55D58D,),
    0x55D910: (0x55B343, 0x55E09F),
    0x55DB20: (0x55B391, 0x55E0C0),
    0x55DF50: (0x55DE1F,),
    0x55E030: (0x55CE49,),
    0x55E100: (0x55D388, 0x55D3EE, 0x55D451),
    0x55F220: (0x55D082, 0x55E20F),
    0x55F280: (0x55D4B7, 0x55E313),
    0x55F300: (0x55D194, 0x55E1C5),
    0x55F440: (0x55D535, 0x55E32D),
    0x55F570: (0x55D14E, 0x55E1E6),
    0x55F600: (0x55D4E9, 0x55E2C5),
    0x55F6D0: (0x55D35A, 0x55D431, 0x55D491, 0x55E24C, 0x55E261, 0x55E276),
    0x55F710: (0x55D504, 0x55D5A7, 0x55D5C5, 0x55E2EE, 0x55E353, 0x55E369),
    0x55F780: (0x55D0DF,),
    0x55F860: (0x55D1E6, 0x55D2AB),
    0x55FA20: (0x55D25A, 0x55D2FD),
    0x55FBA0: (0x55D33F,),
}
VQA_MOVIE_FRAME_STREAM_WINDOWS = {
    0x558230: (0x55B820, "072318fe776d6374317944d0c532087d7b424ca49026f6b98840b84cee9b2408"),
    0x55CB20: (0x55FC36, "c966019f10260d10c307c3d455605b4175cbc1afa3c88d19e4c42267e9d96476"),
}
VQA_MOVIE_FRAME_STREAM_CALLS = (
    0x55CFD3, 0x55D5F6, 0x55D7D0, 0x55D890, 0x55DA16, 0x55DE5F, 0x55DFF4, 0x55E01A,
    0x55E138, 0x55E389, 0x55F23D, 0x55F2A7, 0x55F350, 0x55F4D1, 0x55F58E, 0x55F627,
    0x55F6EA, 0x55F737, 0x55F7C3, 0x55F81D, 0x55F841, 0x55F897, 0x55F8E7, 0x55F90F,
    0x55F99A, 0x55F9BC, 0x55FA07, 0x55FA86, 0x55FB3B, 0x55FB87, 0x55FBD0, 0x55FC24,
)
VQA_MOVIE_CACHE_ONLY_INPUT_CALLS = (0x55ACD3, 0x55CC29, 0x55CCE0, 0x55CD04, 0x55CD1C)
VQA_MOVIE_BUFFER_WINDOWS = {
    **VQA_MOVIE_DECODER_WINDOWS,
    **VQA_BUFFER_ALLOCATOR_ROUTINES,
}
# The opening routine uses the settings pointer, then EBP = decoder+0x40.
# The closing routine keeps the same decoder in ESI.
VQA_MOVIE_BUFFER_LIFETIME_CALLS = {
    0x55A832, 0x55A84A, 0x55A8A6, 0x55A8AF, 0x55AD00, 0x55AD3E, 0x55AD75,
    0x55AEB1, 0x55AEC0, 0x55AEDF, 0x55AEE8,
}
VQA_MOVIE_BUFFER_SWITCH = 0x5589BF
VQA_MOVIE_BUFFER_TABLE = 0x558A00
VQA_MOVIE_BUFFER_SELECTOR_WINDOW = (
    0x5589B0, 0x5589C6, "50507b8cd6beed57d8d11a3bd9a9ce0bfb18af9c7001a4111d7c440493878329",
)
# The movie's audio operations use the same initialized decoder. The
# backend retains the two descriptor callbacks and passes that decoder
# back to them during playback startup and the registered WinMM timer.
VQA_MOVIE_AUDIO_INSTALL = 0x557E88
VQA_MOVIE_AUDIO_CALLERS = {
    **VQA_MOVIE_DECODER_CALLERS,
    0x558370: (0x555F7A,),
    0x5586A0: (0x558605,),
    0x559E80: (0x559DEA,),
    0x55A130: (0x559E06,),
    0x55AEF0: (0x5584F6, 0x5586B8),
    VQA_OPEN_AUDIO_OUTPUT: (0x55AC49,),
    0x5614E0: (0x55AE68,),
    0x561530: (0x55AF3D, 0x55AFDF, 0x55B0B0),
    0x561560: (0x55B066, 0x55B203),
    0x561590: (0x55B2BB, 0x55B2EC, 0x5614EF),
}
VQA_MOVIE_AUDIO_CALLBACK_REFERENCES = {
    0x559DB0: ("vqa_movie_callbacks", VQA_MOVIE_AUDIO_INSTALL),
    0x55A470: ("winmm_timer_callbacks", 0x559FBE),
    0x561760: ("vqa_audio_buffer_callbacks", 0x561492),
    0x5618B0: ("vqa_audio_buffer_callbacks", 0x56149A),
}
VQA_MOVIE_AUDIO_WINDOWS = {
    **VQA_MOVIE_DECODER_WINDOWS,
    0x558370: VQA_MOVIE_SURFACE_WINDOWS[0x558370],
    0x5586A0: (0x5586C9, "507c5fcaedd66e4b3ef0c4f1cffc3945d230acb001ac0ee6410b8e1d450ba6c2"),
    0x559DB0: (0x559E51, "ac598aa970285f09d56bf544a78e1d3173908a4e520a530b248ec057eb75f0e7"),
    0x559E80: (0x55A0B3, "971f177ecd6a56bba9a2d13077a2b9055abcf9bf354673b8b64385bcc1511d66"),
    0x55A130: (0x55A2DC, "e5e9399f2742838739be8ef4a18d7433c80539f305e06bd58cbfbff95f2b2b4e"),
    0x55A470: (0x55A60B, "046b9ca076f5c07d823f9c38d9f4242506f23374219fb0d17fafefaede9f1f92"),
    0x55AEF0: (0x55B2CD, "820d9e85e80663dc2860106be82042c103872913ca509715ac6c98b8f94fa44a"),
    VQA_OPEN_AUDIO_OUTPUT: (0x5614D1, "806ba15106d10cdc62f0060f93ddbf32728890f59b03469c8c7506252e331a56"),
    0x5614E0: (0x561524, "6cbefa674b165b39627c89ce40d65b0765c68374c570faa681ce3b19e5d77b4c"),
    0x561530: (0x561552, "95f2b28422be38bed204522ac4c4c83bbb32a06d3527dd7cd07e53ca86885e56"),
    0x561560: (0x561582, "c973b8da81c2e8b4b5373d5b67629f1fba471c50c2c286b0f28d52c7e36c8ec1"),
    0x561590: (0x5615B2, "26a84f00f23a6569d3d8b294d516267ad14285525dce0a2fb1159a0eadd0d440"),
    0x561760: (0x5618AA, "06ef722ad5721af12214bc040db6f2ad35812b6b0a5c9aa4072585b51979dcc8"),
}
VQA_MOVIE_AUDIO_DEVICE_CALLS = (0x55ACA1, 0x5614A2, 0x5614FE, 0x56153C, 0x56156C, 0x56159C, 0x561884, 0x56189D)
# Slot: (backend store, descriptor write, descriptor offset, uses).
VQA_MOVIE_AUDIO_DESCRIPTOR_SLOTS = {
    0x83A9A0: (0x559F9E, 0x561492, 8, (0x55A27A, 0x55A281, 0x55A5A5)),
    0x83A9A4: (0x559FA7, 0x56149A, 12, (0x55A57D,)),
}
# The settings copy publishes the display operation and clock, with two
# optional hooks left at zero. The game enables option 15 and leaves
# options 4, 10, 11, and 12 clear, selecting deferred drawing and the
# standard playback override when its output mode uses an override.
VQA_DEFAULT_SETTINGS = 0x5D0548
VQA_DEFAULT_SETTINGS_SIZE = 0x88
VQA_DEFAULT_SETTINGS_WINDOW = (
    VQA_DEFAULT_SETTINGS, VQA_DEFAULT_SETTINGS + VQA_DEFAULT_SETTINGS_SIZE,
    "a14c2ddcbcc981ccdf5a7c89ad7e2139afae2da0c4152571112aace9fe0d1417",
)
VQA_MOVIE_OUTPUT_CALLERS = {
    **VQA_MOVIE_DECODER_CALLERS,
    0x555430: VQA_MOVIE_STREAM_CALLERS[0x555430],
    0x556280: VQA_MOVIE_STREAM_CALLERS[0x556280],
    0x558370: (0x555F7A,),
    0x5586A0: (0x558605,),
    0x55A760: (0x557CA7,),
    0x55AEF0: (0x5584F6, 0x5586B8),
    0x55B430: (0x558450,),
    0x55B970: (0x55B132, 0x55B233),
    0x55FC50: (0x55ADF4,),
    0x55FE20: (0x55B9D9, 0x5602FE),
    0x55FF30: (0x560732, 0x560782),
    0x560080: (0x560036, 0x560766),
    0x562640: (0x55AF20,),
    0x562B60: (0x55AF5D, 0x55AFEC, 0x55B40D, 0x560134),
    0x562BA0: (0x55AF63, 0x55B1ED, 0x55B2A5, 0x560146, 0x560453, 0x562B70),
}
VQA_MOVIE_OUTPUT_CALLBACK_REFERENCES = {
    0x558A20: ("vqa_movie_callbacks", 0x557E4A),
    0x559DB0: ("vqa_movie_callbacks", VQA_MOVIE_AUDIO_INSTALL),
    0x560030: ("vqa_frame_callbacks", 0x55FCCB),
    0x5606D0: ("vqa_frame_callbacks", 0x55FCD5),
    0x560760: ("vqa_frame_callbacks", 0x55FCE1),
    0x5607B0: ("vqa_frame_callbacks", 0x55FCEB),
}
VQA_MOVIE_OUTPUT_WINDOWS = {
    **VQA_MOVIE_DECODER_WINDOWS,
    **{site: VQA_MOVIE_STREAM_WINDOWS[site] for site in (0x555430, 0x556280, 0x5562A0)},
    0x558230: VQA_MOVIE_FRAME_STREAM_WINDOWS[0x558230],
    0x559DB0: (0x559E74, "782671407024844ffb6c977dfe97da7d3ca0ccd6178efe00e59f0a80ae094df6"),
    0x55A760: (0x55A775, "46613d1b62ad511f394294875ba724bb1aba3dafb084004328e93b18eb2563dc"),
    0x55B970: (0x55BA47, "6cbb10cb4f2e63014ff64caa2ecac5a14400537ed1c652259bcc38805d3aee73"),
    0x55FC50: (0x560833, "9fa760ca3ec63921c6c35bdc8bf56f033006f295b8200fcae2117efe7a5bd5f8"),
    0x562640: (0x56276D, "9ec803e7e399bc15e9638ffd1d1f42fdf8346a81d08ae0f7a55b80b546408a1a"),
    0x562B60: (0x562BC6, "e61272a6add1682ef17b3d4fb89421dd8681f55eba27f8ea644eada0dd0ae7b1"),
}
VQA_MOVIE_DISPLAY_CALLS = (
    0x55B999, 0x55B9BD, 0x55FE7A, 0x55FEF6, 0x55FF61, 0x55FFD3, 0x560017, 0x5602BE, 0x5602E2, 0x56072B,
)
VQA_MOVIE_OUTPUT_INSTALLATIONS = {
    0x557E4A: (0x48, 0x558A20),
    0x557E6C: (0x50, 0x559C40),
    0x559DCC: (0x50, 0x55A740),
}
# These are the stored targets for the two block formats and the timeline
# clock. Pixel choices depend on block dimensions, output mode, and flags.
VQA_MOVIE_OUTPUT_TARGET_CHOICES = {
    0x55FFF7: (0x55C950, 0x560840, 0x5644B0, 0x564546, 0x564738, 0x564E60, 0x565360),
    0x55FFFF: (0x55BCB0, 0x560840, 0x563020, 0x563C90, 0x564AC0, 0x564FB0, 0x5654A0),
    0x562BA6: (0x559C40, 0x55A740),
}
# Optional hooks at +0x4C / +0x54, the immediate presentation path, and
# the output work-surface allocation are dormant in stock movie playback.
VQA_MOVIE_INACTIVE_OUTPUT_CALLS = (0x55AF84, 0x56031C, 0x560746, 0x56080B, 0x56081C, 0x5626CC, 0x5626EF)
VQA_DIRECTDRAW_ERROR_WINDOWS = {
    0x556650: (0x55670A, "959badda97650127af0b1fe5f7210b9b3bf3ad3d1d1c137be49e75e67f119daa"),
    0x556710: (0x556819, "56d2a5d8f00d31a136079ebe8d41edbb8d7898d7f5277eb2dea7cccef8d24c92"),
    0x556C10: (0x556C60, "b7d1fbc2b2fc3cb77654be426e3faf92f700f4fda34bc457b22c097dc2804e37"),
}
# Address operands in the reviewed loads, followed by the guarded calls.
VQA_DIRECTDRAW_ERROR_CALLBACKS = {
    0x83A980: ((0x5566A2, 0x5567A5), (0x5566AA, 0x5567AD)),
    0x83A95C: ((0x556C52,), (0x556C5A,)),
}
# The windows cover creation and selection of the DirectDraw device, its
# transfer into the movie request, and the acquisition and use of the
# DirectDraw surfaces and DirectSound buffers. The method offsets are the
# 32-bit vtable positions from ddraw.h and dsound.h in the Windows SDK.
VQA_DIRECTX_WINDOWS = (
    (0x48B000, 0x48B0BE, "a9a1391a936f50926b3896d9d3cd23538096858c27ff498f549220656ac46125"),
    (0x48B140, 0x48B189, "ca61e87a4f0a2d26f994e7fb5532d9cf9fb3a0fb11797a679772c34a14e814b2"),
    (0x4B0487, 0x4B0502, "b929745d981a939b26b999d589bf98b4680bb49d12ac1cfd96bfbab96838c11c"),
    (0x555520, 0x555A3A, "80ba0860eb497f7c31466c5ec502c2a4a053fb8c70b32a11c8a049c0b0acc2f7"),
    (0x5563A0, 0x556C60, "5086cec8ac20e748bcb5f1ea22c43eb9a1fce0338ef57e14234c90c2a277d1dd"),
    (0x559C40, 0x55A73D, "458c3a52ca3bdd9be91d4887c5a12b65451b97d5899477975787c7ca4789ffd0"),
    (0x584090, 0x5840A0, "dc3ca51ee680125ba815cbce6c7c0d8e82f979cd9df015ca3ec29438487ec5d2"),
)
DIRECTDRAW_CREATION_THUNKS = {0x56E0FE: 0x581018}
VQA_DIRECTX_CREATION_THUNKS = {**DIRECTDRAW_CREATION_THUNKS, 0x56E10A: 0x58102C}
# Interface: offset: (method, original call sites).
VQA_DIRECTX_METHOD_CALLS = {
    "IDirectDraw": {
        0x14: ("CreatePalette", (0x5569CF,)),
        0x18: ("CreateSurface", (0x556435,)),
    },
    "IDirectDrawSurface": {
        0x08: ("Release", (0x5566CD,)),
        0x14: ("Blt", (0x55690B,)),
        0x58: ("GetSurfaceDesc", (0x556410, 0x556BA8)),
        0x64: ("Lock", (0x55679A,)),
        0x6C: ("Restore", (0x556C2A,)),
        0x7C: ("SetPalette", (0x556A89,)),
        0x80: ("Unlock", (0x556694, 0x55684E)),
    },
    "IDirectDrawPalette": {
        0x18: ("SetEntries", (0x556AAC,)),
    },
    "IDirectSound": {
        0x08: ("Release", (0x5555A3, 0x55560B)),
        0x0C: ("CreateSoundBuffer", (0x55A065, 0x55A252)),
        0x10: ("GetCaps", (0x559F6D,)),
        0x18: ("SetCooperativeLevel", (0x555585,)),
    },
    "IDirectSoundBuffer": {
        0x08: ("Release", (0x5555E7, 0x55A1A4, 0x55A437)),
        0x10: ("GetCurrentPosition", (0x559D58, 0x55A50E)),
        0x24: ("GetStatus", (0x55A4EB,)),
        0x2C: ("Lock", (0x55A667,)),
        0x30: ("Play", (0x55A16C, 0x55A2AB, 0x55A3E2, 0x55A5CC)),
        0x34: ("SetCurrentPosition", (0x55A29F, 0x55A543)),
        0x38: ("SetFormat", (0x55A092,)),
        0x48: ("Stop", (0x5555DC, 0x55A19C, 0x55A395, 0x55A42B, 0x55A52D)),
        0x4C: ("Unlock", (0x55A703,)),
        0x50: ("Restore", (0x55A521,)),
    },
}
# The device is returned by DirectDrawCreate or queried for IID_IDirectDraw.
# CreateSurface and the attachment callback supply the primary, back, and
# cursor surfaces. CreateClipper publishes the clipper used by both modes.
DISPLAY_DIRECTDRAW_WINDOWS = (
    (0x48A040, 0x48A119, "19da0f1608cc1c37a2a832d20716f046c13118625a6b6a724dd776998ee0a36e"),
    (0x48A120, 0x48A184, "2a8b740fbb35a300f9042f422dbdf7d734d817941e59c69a7663f1cc333a0b44"),
    (0x48A220, 0x48A5CB, "4494fd9b9510067c243e23ef641b9f417036cd879887c8971800745c38d70610"),
    (0x48A600, 0x48A817, "84c54b4e9dda8f045bb9613a1066a0edd5b042af705a1d16bc1f32a7526ccecb"),
    (0x48AAF0, 0x48B1E9, "1a7e5b4f0d80a738b8766d3091a90249526e79430b5f7256eace626f64de2faa"),
    (0x48B350, 0x48B676, "d93e0d18cb5892b530dfd1af15557461d48f34768a25648079c31adbc8300c9f"),
    (0x48B840, 0x48BE44, "a32a95402358fac267d908e58a102925f1a456cfc0df07acfa2be68528a90f89"),
    (0x48BF70, 0x48C059, "804bc28524bb41f24d30ab1fd2bb7bfd495b9e1306865e19026833edb558c28b"),
    (0x584090, 0x5840A0, "dc3ca51ee680125ba815cbce6c7c0d8e82f979cd9df015ca3ec29438487ec5d2"),
)
DISPLAY_DIRECTDRAW_METHOD_CALLS = {
    "IDirectDraw": {
        0x00: ("QueryInterface", (0x48B152,)),
        0x08: ("Release", (0x48B0B2, 0x48B121, 0x48B1BE)),
        0x10: ("CreateClipper", (0x48AE48, 0x48AFC5)),
        0x18: ("CreateSurface", (0x48A656, 0x48AE0D)),
        0x20: ("EnumDisplayModes", (0x48B072,)),
        0x2C: ("GetCaps", (0x48B101,)),
        0x4C: ("RestoreDisplayMode", (0x48A136,)),
        0x50: ("SetCooperativeLevel", (0x48AD74, 0x48AF6A)),
        0x54: ("SetDisplayMode", (0x48ADA1,)),
        0x58: ("WaitForVerticalBlank", (0x48B649,)),
    },
    "IDirectDrawClipper": {
        0x08: ("Release", (0x48B19E,)),
        0x20: ("SetHWnd", (0x48AE5C, 0x48AFD9)),
    },
    "IDirectDrawSurface": {
        0x08: ("Release", (0x48B1DE, 0x48B39C, 0x48B3B1)),
        0x14: ("Blt", (0x48A7DE, 0x48ACAD, 0x48B88E, 0x48B959, 0x48B9F5, 0x48BAF3, 0x48BC08, 0x48BC49, 0x48BD39)),
        0x24: ("EnumAttachedSurfaces", (0x48AE34, 0x48AEBA)),
        0x2C: ("Flip", (0x48AB39, 0x48AB78)),
        0x48: ("GetFlipStatus", (0x48A257, 0x48A281)),
        0x58: ("GetSurfaceDesc", (0x48A428, 0x48A74F)),
        0x60: ("IsLost", (0x48A2DF, 0x48A2FF, 0x48A32C, 0x48A34E, 0x48A3F6, 0x48AB0A, 0x48ABE5)),
        0x64: ("Lock", (0x48A69E, 0x48A6EC)),
        0x6C: ("Restore", (0x48A2EE, 0x48A30E, 0x48A33B, 0x48A35D)),
        0x70: ("SetClipper", (0x48AE6E, 0x48AFEB)),
        0x74: ("SetColorKey", (0x48BE2E,)),
        0x80: ("Unlock", (0x48A6B9, 0x48A6FB)),
    },
}
# The capability check queries IID_IDirectDrawGammaControl on the primary
# surface. The indexed palette is created separately. Their Release wrappers
# have identical bodies and get different interface slots from 00433C20.
DISPLAY_DIRECTDRAW_AUXILIARY_WINDOWS = (
    (0x433C20, 0x433CC4, "37121fa6947f1a7f9e9f28cb97f330f115c9c1ea55f34b70a5edf9d7c8bb0abf"),
    (0x4348C0, 0x43491D, "096081a610e07d067ab834077a965c85b77dde92df9c2c4c2a96acf1e6fa9b97"),
    (0x434B60, 0x434CBD, "10dd70b5e9fac29eb866828d9f6b6362026722c3e736ebcd9c38c9d6fefd0390"),
    (0x434FB0, 0x435035, "a00ff83ac1f2ee4dc200b7f6b907da8b998dc86eb603b598d84ed434effd3c3f"),
    (0x4352E0, 0x43537E, "69f30b16f594fe74ecec9c8e9b0011b45189e483e666a9bfc361fb1952df2945"),
    (0x435380, 0x435399, "ff282deb9080a5646d9486f8ad7fc4038e1bbeca1184186972f4ac35c3f4a46b"),
    (0x4353A0, 0x4353B9, "ff282deb9080a5646d9486f8ad7fc4038e1bbeca1184186972f4ac35c3f4a46b"),
    (0x444F90, 0x444FB2, "d36b894000d80698d1ea4cc4390fd06b0edd8062e99fc74a8a2379568ff7f6ef"),
    (0x444FC0, 0x444FD9, "2949417fbb9a5452e6c01a6c92b7cf8ce106a4c47c78d720ae0910e95d80da3b"),
    (0x48C940, 0x48C97B, "458ebd0e2ceded6c1e1f773064891b08c9ed80ab7e7466dc38c4e4542fad6039"),
    (0x4AD180, 0x4AD1D1, "154700ff1300971adae3bf8be789f21902fab2c13f8018b41e7aa15f14a82a6e"),
    (0x4AD1E0, 0x4AD29F, "f284a0aeb9ff2962d0d113285e164d0a1d9f4c95542cd09d459d502520e10fec"),
    (0x584080, 0x584090, "629cd7bf5f5f01c18da652416c45ee34d80102132db2a9b3ebd220099060aa69"),
)
DISPLAY_DIRECTDRAW_AUXILIARY_METHOD_CALLS = {
    "IDirectDraw": {
        0x14: ("CreatePalette", (0x434FFA,)),
        0x28: ("FlipToGDISurface", (0x48C94C,)),
        0x2C: ("GetCaps", (0x435333,)),
    },
    "IDirectDrawPalette": {
        0x08: ("Release", (0x4353AE,)),
        0x18: ("SetEntries", (0x4348F7,)),
    },
    "IDirectDrawGammaControl": {
        0x08: ("Release", (0x43538E,)),
        0x10: ("SetGammaRamp", (0x434C99,)),
    },
    "IDirectDrawSurface": {
        0x00: ("QueryInterface", (0x435363,)),
        0x14: ("Blt", (0x4AD1BB,)),
        0x44: ("GetDC", (0x444FA9,)),
        0x64: ("Lock", (0x4AD216,)),
        0x68: ("ReleaseDC", (0x444FD5,)),
        0x7C: ("SetPalette", (0x435019,)),
        0x80: ("Unlock", (0x4AD28C,)),
    },
}
# DirectInputCreateA publishes separate factories for the mouse and keyboard.
# Both initializers pass version 0x300 and use the device pointers returned for
# GUID_SysMouse and GUID_SysKeyboard in the acquisition and polling paths.
DIRECTINPUT_CREATION_THUNKS = {0x56E180: 0x581024}
DIRECTINPUT_WINDOWS = (
    (0x47D8B0, 0x47D8BC, "af41697d4465c44b84be1900d3dad08878925d09db0075f996cec9a01fcf22f6"),
    (0x47D8C0, 0x47D8CC, "7593ee90d3595dd056cc3b4d1d7aecc34e1b74c246a35f8ba8766cb194e59254"),
    (0x47D8D0, 0x47DA6B, "4b91b3f8978a7bb125c6ba815aee965a7dad8460820ff7cc74bc63bb8b4ffb56"),
    (0x47DB20, 0x47DBBB, "cca4ddd7c52f169392e23fcc6b00bf9d7a8f262b1a57180668871af568a0c22c"),
    (0x47FA80, 0x47FB0A, "6029aa2d03aef31c0b6de7085df9d67d217d999394662115c183d7e391666e0e"),
    (0x47FB10, 0x47FCB4, "f2cfeeb69fa29f8dee97a65bbf3fc7a7cc1873a3e05ad9402f59b7b4676dc246"),
    (0x47FCC0, 0x47FCD7, "202abc6583d14455c8f8095a37f9422072afd92db44b7a5e74ed9d538b0851d7"),
    (0x584020, 0x584040, "d203a15c18bfdcc9621dfdfc25fa6ae74ef8b825e3d9154056fcb3661fa3fd33"),
)
DIRECTINPUT_METHOD_CALLS = {
    "IDirectInputA": {
        0x08: ("Release", (0x47FCD3,)),
        0x0C: ("CreateDevice", (0x47D915, 0x47FB65)),
    },
    "IDirectInputDeviceA": {
        0x0C: ("GetCapabilities", (0x47DA1F,)),
        0x18: ("SetProperty", (0x47D998, 0x47FC3F)),
        0x1C: ("Acquire", (0x47D8C8, 0x47D9DE, 0x47DB9F, 0x47FAF6, 0x47FC71)),
        0x20: ("Unacquire", (0x47D8B8, 0x47FCC8)),
        0x28: ("GetDeviceData", (0x47DB66, 0x47FAB4)),
        0x2C: ("SetDataFormat", (0x47D9BC, 0x47FB9C)),
        0x34: ("SetCooperativeLevel", (0x47D946, 0x47FBDD)),
    },
}
# THNG initializes both callbacks, replaces them through the case-sensitive
# table lookups, and copies the selected functions into each new object.
OBJECT_DAMAGE_REGISTRATION_WINDOWS = (
    (0x4E2D3A, 0x4E2D4E, "feec4da8fdc7bb84cd35b24c3eb04561507df215eb6f3e7d8e79ab173cb92411"),
    (0x4E36EA, 0x4E3702, "af1d88c580b9935197ed9890beda118df208dc40446ad16a99370abd9cde5354"),
    (0x536C60, 0x536D7E, "387ebbbd6f2667fd44d1d883d34c75c1d896877fd2dda8c7b9fbe9062fd2749d"),
    (0x5CA058, 0x5CA0B8, "4e302049d3c043ab796ccae5319f70e35d2a235102096e952ca5af782a6f0bf1"),
    (0x5CA0B8, 0x5CA0D0, "a2eeb2a3ebb42872977015908880c1e3e8046ba43f12a54101b42fc1b6aba317"),
)
# Callback kind: object field, original arguments, name table, row count, default.
OBJECT_DAMAGE_REGISTRATIONS = {
    "damage": (0x2CC, ("target", "source", "weapon", "damage", "damage_type"), 0x5CA058, 11, 0x4E0B30),
    "damage_sound": (0x2D0, ("target", "source"), 0x5CA0B8, 2, 0x532E20),
}
# These sites call the receiver's +0x2CC field after pushing that receiver.
OBJECT_DAMAGE_FIELD_CALL_SITES = (
    0x4E057B, 0x4E0713, 0x4E0D05, 0x4E1609, 0x4E1762, 0x4E27C1, 0x4E8543,
    0x4E8838, 0x4E88A5, 0x4E947E, 0x4E9941, 0x4E9BB9, 0x4E9E2F, 0x4E9FCA,
    0x4EA05D, 0x4EA1D4, 0x4EA298, 0x4EA3B6, 0x4EAE24, 0x4EB150, 0x4EB600,
    0x4EB707, 0x4EB844, 0x4EBDB5, 0x4EBDDF, 0x4FE006, 0x5110D7, 0x513002,
    0x51B5BC, 0x52C603, 0x52DF33, 0x52FD47, 0x5300CB, 0x5317DE, 0x5385F6,
    0x53D92F, 0x53DA26, 0x54879B, 0x54934A, 0x5493F5, 0x549625, 0x549775,
    0x549907, 0x5499ED, 0x549AD5, 0x549C2D, 0x549D0D,
)
# Energy Bolt captures the callback field address or the object itself before
# converting the damage, then reloads the target argument before dispatch.
ENERGY_BOLT_DAMAGE_WINDOWS = (
    (0x52E8FE, 0x52E936, "1a7d1bc1d95f84278da00e2255d34e13b0b860f8732e26a88b9e30cc7ff4d281"),
    (0x52EB2B, 0x52EB51, "c6a37744c25a6c7bb96e12197161ad0e9bf6c6ff02210c00260c39a41cd64c3f"),
)
DAMAGE_SOUND_DISPATCH_WINDOW = (0x4E1039, 0x4E1064, "7d3c1c9416900f86d43c26b4e72093508d5892a949a2cd62cee9ca32f81b83ad")
# Death and collision use 16-byte rows with both a handler and an optional
# parameter parser. The constructor copies the chosen handler to a live object.
OBJECT_COLLISION_DEATH_REGISTRATIONS = {
    "collision": (0x2B8, ("object", "other", "normal"), 0x5CA1B8, 54, 0x536F98, (
        (0x4E35DA, 0x4E35F0, "30483a76ae34bedb5cea9f16916a4b101ab7aac36cdfc8b50d3417e407c8573b"),
        (0x536EC0, 0x536FAC, "307e1246af6ade827c8d0e8a1504369836c07c4cf5fca727ff8b78441165d0dd"),
        (0x5CA1B8, 0x5CA528, "acece5d6266abb2acfb9fbf939dfcc118a82c259f350f2a75fee5e8e7b659aa0"),
    )),
    "death": (0x2D4, ("object",), 0x5C9EA0, 14, 0x536C4C, (
        (0x4E3702, 0x4E3728, "1d7fd662ac3b2b31eab46b03c3ac1a18aec7dac895ac4c8af2acfa4c2ab3f6cd"),
        (0x536B80, 0x536C60, "eb0873e35466ce44731ea3f10bb4394048ce302501590864c9cf13af69cafa81"),
        (0x5C9EA0, 0x5C9F90, "d93492c378fb59bacd350f3f2227586511ac852335521ddac1209e59fc21c66f"),
    )),
}
OBJECT_COLLISION_FIELD_CALL_SITES = (0x52BD0A, 0x53780B, 0x537841, 0x53BED6, 0x54876A, 0x5487D2)
# Each window starts at the load of the object's callback field and covers
# the arguments, null check and indirect call that consume that value.
OBJECT_COLLISION_DEATH_REGISTER_CALLS = {
    "collision": {
        0x51C04F: (0x51C041, 0x51C054, "da789152dc21cf6bdee4c4798fe0a2f51a71ab262b4714789ee026d053eae134"),
        0x53AC34: (0x53AC25, 0x53AC39, "140f528db3325e58f1b2e69c02a681bbfc02959b9b56d4c2f83eaa31b232c489"),
    },
    "death": {
        0x4E99E6: (0x4E99D5, 0x4E99EB, "6694131c6de8b46eef331dddc823070e308a498820a32d2061f89bacba02ee16"),
        0x4E9D54: (0x4E9D49, 0x4E9D59, "bbb20ab9758419da6baad68109819c2111cc15b9f7fb250ac094f530aa49cd08"),
        0x4EE6BA: (0x4EE6AF, 0x4EE6CB, "48ca256d0a262104a752274cb9ccdb396f4714ecb9ecd6857adc3b5b69d090c1"),
        0x53B924: (0x53B910, 0x53B933, "10bd553df30da37b4f19124bb585b05f0f73b78dba8503ee5fa8a8d05ccb9bf0"),
    },
}
# The THNG transfer parser installs a table entry in the object type. Object
# creation copies that pointer to the live object at +0x2C0.
OBJECT_TRANSFER_REGISTRATION = (0x5C8B48, 28, (
    (0x4E3627, 0x4E3633, "918a2481633a30f6425a784742313d3c2aedbc1e9a05e4d817a81306c3987501"),
    (0x5360A0, 0x53612E, "f7a4f9b388d5485a6826c5f4feab226a9fa64e5bce9450e279258ba01c786969"),
    (0x5C8B48, 0x5C8C30, "216ebd8273a45927a9cf1733172f8ef413e8a983e71292a1d02cfe2a3c27d242"),
))
OBJECT_TRANSFER_NULL_PUSH_CALLS = (0x41AE87, 0x41AF3B, 0x41B0FA, 0x4CFD7E, 0x4F73DB, 0x51DFCB)
# Nested inventory pushes a zeroed register. The two prefab callers pass a
# rectangle, and ObjectData passes its rectangle only when a region is present.
OBJECT_TRANSFER_CONTEXT_WINDOWS = {
    0x4F3EE7: ("null", (0x4F3E30, 0x4F3F4F, "60625f0c7189fdd6aaae7204a2df3ab683c20c3875835872cf69da88fdd78bd2")),
    0x4D0416: ("region_bounds", (0x4D0410, 0x4D0423, "99a9f7f3fd061603a537267c859c207e359851f1846e90fc1fc8d67c5deff2f0")),
    0x503AB8: ("region_bounds", (0x503AB2, 0x503AC5, "3cf0131b180d98dfc7baffb91b862f6f0baac7c8a64b5173dde1a62168a5d63b")),
    0x504F12: ("optional_region_bounds", (0x504F00, 0x504F1F, "181338c7817ea4c5c46622fd6c5eb18c4effcfcb325ac2eccdec0fa18520bd81")),
}
# USE selects a handler and an optional parameter parser, then object creation
# copies the handler to the item. Its receiver is the second callback argument.
OBJECT_USE_REGISTRATION = (0x5C8DD8, 16, 0x5364C1, (
    (0x4E3633, 0x4E363F, "8870104c9f7ff17556fbf0879f3b106db44e8478ddc09a6dc81c13afca216411"),
    (0x5363F0, 0x5364D5, "8b1ecfadd06bd7decea3d3b0a9bc3b2995d2e3320fdf52ef65158d3b1bae4480"),
    (0x5C8DD8, 0x5C8EE8, "5c58b950d813b107aadf4af5c8747de11954c363293243f5a11f99398062921b"),
))
OBJECT_USE_DISPATCH_WINDOWS = {
    0x4EAB54: ("sign_collision", (0x4EAB40, 0x4EAB5E, "b794c9150dffc08516885f6552c9d538a337f6ecdd0e5f09013a210ace354cbd")),
    0x4F337F: ("food_pickup", (0x4F3350, 0x4F3388, "8bddb94ef8c604a21cabd80e18cd1795350ab1d98e321f6e0a199dbb9af4e07b")),
    0x53F91B: ("inventory_use", (0x53F8E0, 0x53F927, "3f0d7bbdfe0030d3edab94de84a6a862c7c81c8856c92d17d40684d6cdf52267")),
}
# The inventory registrations use 12-byte rows with a handler and optional
# sound parser. The constructor copies their handlers into the live item.
OBJECT_PICKUP_DROP_REGISTRATIONS = {
    "pickup": (0x2C4, ("owner", "item", "report_pickup", "report_equip"), 0x5C97E0, 16, 0x5367A1, (
        (0x4E36CD, 0x4E36DE, "f7a89f7f40f18e06575353f6270a4bf121a812affbca73df46e5893e77f973f3"),
        (0x536710, 0x53682E, "dff03077780ba5bfd1280fdd2922ab5c11a4946ef46f3c7c2667ab3fc8002c8d"),
        (0x5C97E0, 0x5C98AC, "96f49930aab4a2df06c68a59f451fd9f3e87783aea3a12c3f51e31037f7632c0"),
    )),
    "drop": (0x2C8, ("owner", "item", "position"), 0x5C9D68, 11, 0x536AB1, (
        (0x4E36DE, 0x4E36EA, "b638dd20abd445619b51a2090094f72a4b9a4d78b40db4ede21b42526d533def"),
        (0x536A20, 0x536B3E, "287f8f67e9fc0fdf4538eaecb473c7422e6da8e4bd19d6022b2715102ccc20d9"),
        (0x5C9D68, 0x5C9DF8, "dee761f78e31822d280803651b5c4fe790c17a99db2110aeb7c08e65f874c046"),
    )),
}
# Call address: (context, optional register load, exact instruction window).
OBJECT_PICKUP_DROP_DISPATCH_WINDOWS = {
    "pickup": {
        0x4EC163: ("quest_ankh_award", None,
                   (0x4EC159, 0x4EC16C, "2259974d3c5407d729107c16b11b02d3b962b158b71129747ee8eb7180d18072")),
        0x4F3762: ("inventory_placement", 0x4F374B,
                   (0x4F374B, 0x4F3777, "923e70130d75a1c9aabd71f5a5e5b4df4c0f44e66974110d1407c48a33df7f96")),
        0x5102AB: ("single_shop_purchase", 0x51029B,
                   (0x510292, 0x5102B2, "c58a49613b5bc3e5a8540583abf851310244307595df1c9a1434cd6fe52cc262")),
        0x5107F7: ("bulk_shop_purchase", 0x5107E7,
                   (0x5107E7, 0x510808, "c7524da800d4e77e43642167fc195982dc9da754545f141b1e93730890aa871a")),
    },
    "drop": {
        0x4ED804: ("inventory_drop", 0x4ED7DA,
                   (0x4ED7DA, 0x4ED80B, "f4e7f6ebd5f4d478f9f75faef0b2ce07b878a064f1600ad2c49fd1abf28f8983")),
    },
}
# The THNG reader chooses an attribute parser from its named registrations.
# CREATE places its selected callback on the type, and each new object calls
# that type field after restoring the pooled network code.
OBJECT_CREATION_DISPATCHES = {
    "attribute_parser": (0x4E32F6, 0x5B82B0, 8, 28, ("type", "archive", "attribute_value"), (
        (0x4E3220, 0x4E3316, "dbf0f51c574180a2d7f236ebcdaf4efdcdbb432e47f1e2165ed99d3831c2d6fd"),
        (0x5B82B0, 0x5B8398, "d5ad0dc02458ae46c47e7261c69418177297c0d3df02205c49092200e9ec455c"),
    )),
    "create": (0x4E3794, 0x5C99A8, 12, 10, ("object",), (
        (0x4E3470, 0x4E380C, "86e273b889264c0943e165ac5ae3bb7a1d80e106a57907941b0ee47ac8f506b5"),
        (0x536830, 0x5368C0, "2782f3b21ee2edfd96f4b1d4d9e6c36d10285ec8294c5f6cd61daa7c8a054d22"),
        (0x5C99A8, 0x5C9A2C, "64b391852c6ef91463774896a55fccd21f5bc23ce2b6d37faad78d565406b67d"),
    )),
}
# INIT and UPDATE use 16-byte rows and skip the parameter parser when the
# size field is zero. INIT passes the type, and UPDATE passes the data record.
OBJECT_INIT_UPDATE_REGISTRATIONS = {
    "init": (0x2B0, 0x5C9AD8, 21, 0x536A01, (
        (0x4E358D, 0x4E3599, "8e77e7dac87bb372b01b2fdefeedaec42ddccf399a0b2f1c02c02b43b476bfb5"),
        (0x536930, 0x536A15, "1e4e3ea550304b32c77da35a145a56d4a45465427f833240f5d83e36a97eb4be"),
        (0x5C9AD8, 0x5C9C38, "b75fa46e068d103fe146e41b9f2dc6beaa00960ea672e8f6e839315785373c82"),
    )),
    "update": (0x2E8, 0x5C8FF8, 58, 0x5366F1, (
        (0x4E3680, 0x4E368C, "b435d7986ddef3d6814ce42208141795b250cbe03b6b95baf36c2e0aeb3eeba9"),
        (0x536620, 0x536705, "f98497d6f9cfbd3f101a47b573e1228f5faa7be0d52d99cbbe3e8ed400f4e9ac"),
        (0x5C8FF8, 0x5C93A8, "380632e9928fec778ae99cdac7db6eeb468d4aa5ba92b749ed6dfae5b9224784"),
    )),
}
OBJECT_INIT_UPDATE_DISPATCH_WINDOWS = {
    "init": {
        0x4DAD39: ("pending_world_object", 0x4DAD2D,
                   (0x4DAD2D, 0x4DAD3E, "9ae61780e6f0f358ec178a55059e6d0ed70db820b3e4cb34c34d1551bf180264")),
        0x4EF771: ("respawn_inventory_item", 0x4EF764,
                   (0x4EF764, 0x4EF776, "c511463a542595574b5c21109eb2f682b961d0482d61eb66205287452478dff4")),
    },
    "update": {
        0x51B1AD: ("world_player", 0x51B18E,
                   (0x51B18E, 0x51B1D4, "33427e5b5c4f687f80eb5d314c692017f88909281530006f02fb12fc062ebda5")),
        0x51B1CF: ("world_non_player", 0x51B18E,
                   (0x51B18E, 0x51B1D4, "33427e5b5c4f687f80eb5d314c692017f88909281530006f02fb12fc062ebda5")),
        0x51B3E5: ("missile", 0x51B3DA,
                   (0x51B3D3, 0x51B3EA, "1388258b75cc88a8d3e1ef2e4a22d0849332a314bb4efeb4850dcdc13b97168f")),
    },
}
# The player join clears a player field between pushing the arguments and
# calling through Object +0x2B0, so verify the entire instruction window.
OBJECT_JOIN_INIT_CALL = (0x4DE010,
                         (0x4DDFFF, 0x4DE016, "0e53dc6d23592260fc23d904059409763f7f5d9736af21c41392a35013776611"))
# Each action ID selects a row containing its start, update, end and cancel handlers.
MONSTER_ACTION_TABLE = (0x5BFEC8, 16, 38)
MONSTER_ACTION_TICK_WINDOW = (0x50A746, 0x50A7BB, "f7ee1b21778c55f002df7cea528bb319eedfb23f0d2453369334abe1e8fad28d")
# The action functions cache the monster update pointer at entry and load
# its current MonsterDef before looking up the action-specific callback.
MONSTER_DEFINITION_CALLBACK_WINDOWS = {
    (0x532440, 0x532540, "78754785d94c7cb37a7831051aa198992e156c6882f991b1fb9f203dc716e1fc"): (
        0x5324F5, 0x5324A5, 0x53249F, X86_REG_EDI, X86_REG_ECX, 0xEC, "melee_strike",
    ),
    (0x544C40, 0x544CA0, "cf6e0702fbe21471d053172bf8d6ec6a1b8e45b59a3ad0603626e2b125ef5265"): (
        0x544C8D, 0x544C82, 0x544C79, X86_REG_EDI, X86_REG_EDX, 0xE4, "dying",
    ),
    (0x544D80, 0x544E60, "4924778e43ec251093815573abbcc95e76addce8626388edfd69d185d6f4e6dc"): (
        0x544DCF, 0x544DC4, 0x544DBE, X86_REG_EBX, X86_REG_EAX, 0xE8, "dead",
    ),
}
RADIAL_PUSH_CALLBACK_WINDOWS = (
    (0x52E040, 0x52E0DF, "305f9d955d6010a6a1045e753d5a5b3a45724c3fff74593a483b97a68eec02a5"),
    (0x52E0E0, 0x52E206, "29e2729e504f45d68a175679d5d3c0183ef5815089f88754c28c840d6d1b6221"),
)
MONSTER_ACTION_DISPATCHES = {
    0x50A1E4: ("end", 8, (0x50A1B1, 0x50A1E9, "29e328f49ee045c7b2732b96221a6570d093ae4ba2e70bf586e32045057ebdd1")),
    0x50A2E6: ("cancel", 12, (0x50A2C2, 0x50A2ED, "deceb26d6014758aaa092698d16a8e9f29340860bef76c5eed62ac7963465329")),
    0x50A792: ("start", 0, MONSTER_ACTION_TICK_WINDOW),
    0x50A7B5: ("update", 4, MONSTER_ACTION_TICK_WINDOW),
}
# The client THNG parser reads a DRAW name, calls the selected parser and
# publishes the draw function copied onto the drawable by 0044D13F.
CLIENT_THING_DRAW_PARSER = 0x44C2CE
CLIENT_THING_DRAW_WINDOWS = (
    (0x44C200, 0x44C2E7, "d399ee7202e5a00be9c9f32a667e2b4c22236f98ac60e6896ed5dc3cb3cdcf2b"),
    (0x5A3528, 0x5A3988, "ab57a447e7ecd80e510bada44c24c711510d4f83d9a820a58dcdaabb553424bb"),
)
# Quest briefing looks up each preview by name. The renderer reloads its
# cache after position mapping and passes the current drawable to its DRAW.
QUEST_PREVIEW_WINDOWS = (
    (0x44E110, 0x44E31F, "c8ea9849ea00dca65faa31a0caa13322b31fe3336569fed05b478df9d766d54c"),
    (0x44F300, 0x450155, "3960a887fd69ab104d5173adadfc3dea92f5b84a28339dda76cb12be108f9bb8"),
)
QUEST_PREVIEW_CACHE_WRITES = (
    (0x44E134, 0x44E147), (0x44E163, 0x44E176), (0x44E18C, 0x44E19F),
    (0x44E1B5, 0x44E1C8), (0x44E1DE, 0x44E1F1), (0x44E207, 0x44E21A),
    (0x44E230, 0x44E243), (0x44E259, 0x44E26C), (0x44E282, 0x44E295),
    (0x44E2AB, 0x44E2BE), (0x44E2D4, 0x44E2E7), (0x44E2FD, 0x44E310),
)
QUEST_PREVIEW_DRAW_CALLS = {
    0x44F47C: (0x44F46D, 0x44F472), 0x44F562: (0x44F556, 0x44F55B),
    0x44F701: (0x44F6F5, 0x44F6FA), 0x44F7F2: (0x44F7E6, 0x44F7EB),
    0x44F99A: (0x44F98E, 0x44F993), 0x44F9D0: (0x44F9C4, 0x44F9C9),
    0x44FA06: (0x44F9FA, 0x44F9FF), 0x44FAF8: (0x44FAEC, 0x44FAF1),
    0x44FB2E: (0x44FB22, 0x44FB27), 0x44FCD4: (0x44FCC8, 0x44FCCD),
    0x44FD0A: (0x44FCFE, 0x44FD03), 0x44FD40: (0x44FD34, 0x44FD39),
}
# Each verified routine branches to the end of an unrolled pixel loop minus
# the byte length of the operations for (clipped row width & 31) pixels.
# Jump address: (zero-remainder address, bytes per pixel operation).
VQA_INDEXED_ROW_DISPATCHES = {
    0x558AA0: (0x559023, "2b2a05c3c89d1b890657a0b0abc18cf4f05e72e5eafcc203eded388c6d104aa0", {
        0x558CC6: (0x558E09, 10),
        0x558EBB: (0x558FFE, 10),
    }),
    0x559030: (0x559A99, "5dc730644f184f21485ca37cac301b506d1ee42a3c5133206c6f3df61e8ff3b9", {
        0x5592C3: (0x5593E6, 9),
        0x559440: (0x5595E3, 13),
        0x55963E: (0x5597E1, 13),
        0x55983B: (0x559A5E, 17),
    }),
}
MOVIE_COMPLETION_SETTER = 0x4B0640
MOVIE_COMPLETION_DISPATCH = 0x4B0605
MOVIE_COMPLETION_SLOT = 0x714A48
# The clock selector installs one of the two built-in millisecond providers.
PLATFORM_CLOCK_TAIL = 0x416BB0
PLATFORM_CLOCK_SLOT = 0x62F198
PLATFORM_CLOCK_INSTALLS = {0x416B5C: 0x416BC0, 0x416B6A: 0x416BF0}
# The tab setup and button paths publish only values 0 through 3. The
# store at 004BDE4C uses ESI, which is zeroed at 004BDE37.
ADVANCED_SERVER_REFRESH_TAIL = 0x4BDFC4
ADVANCED_SERVER_TAB_SLOT = 0x715CF4
ADVANCED_SERVER_REFRESH_TABLE = 0x5B2F30
ADVANCED_SERVER_TAB_STORES = {
    0x4BDC9A: 0, 0x4BDCDC: 1, 0x4BDE1C: 1, 0x4BDE4C: 0, 0x4BDE78: 2, 0x4BDEA8: 3,
}
ADVANCED_SERVER_REFRESH_TARGETS = (0, 0x454120, 0x453750, 0x453750)
# The temporary setter is called only by DrawCachedParticleSprite_4B0820.
# The second call restores the value returned by the first call.
SPRITE_PIXEL_READER_SLOT = 0x973F58
SPRITE_PIXEL_READER_SETTER = 0x47D5B0
SPRITE_PIXEL_READER_SWAP_CALL = 0x4B0839
SPRITE_PIXEL_READER_RESTORE_CALL = 0x4B0855
SPRITE_PIXEL_READER_OVERRIDE = 0x4B0B20
SPRITE_PIXEL_READER_WINDOWS = (
    (0x47D200, 0x47D2A3, "d9cbdf7becb0eae1774b1d80a526f5767fa3d17f58a395e1e92ffcc5d717af45"),
    (0x47D5B0, 0x47D5C0, "89db03ca00f0b90f89843ef18c972c8188ec5d3a774cbc877f7805c01faaaa1f"),
    (0x4B0820, 0x4B0862, "3e0eb00fd4a1904481ea4b91facb0c35b2b674bfa5c4b4e8fbd48196347ca5b1"),
)
SPRITE_PIXEL_READER_REFERENCES = (
    0x47689D, 0x476B2E, 0x47D295, 0x47D5B5, 0x47D5BB, 0x47D5E9, 0x48C0C7,
    0x48C20B, 0x48C32B, 0x4AF6A1, 0x4C60DE, 0x4C626E, 0x4C786E, 0x4C79FE,
)
BITMAP_GLYPH_DRAW_SLOT = 0x69BAD4
BITMAP_GLYPH_SELECTOR = (0x43F1C0, 0x43F1E8, "e5ab08742d4f27f51729a76dbfd9632479a87cb9280c8fa192c94a1c4f96ca8d")
RECTANGLE_RENDERER_SELECTOR = (0x49CB50, 0x49CC52, "bfc42bbd4b07514d50a233b52e64c34741fc231cfff7e5eeed6091c2cbe175e5")
WALL_RENDERER_SELECTOR = (0x430CC0, 0x430D3E, "22c7e7aefd036ec7fedeecc00c93b36580a08fdd11386ea6e281bf1d7562130e")
CIRCLE_RENDERER_SELECTOR = (0x4B0B30, 0x4B0B71, "3e6bd54ce3daa5099f57f04d2c3b05c23ac5bfafba7309d1a520f7454a597107")
CURSOR_RENDERER_SELECTOR = (0x48B1F0, 0x48B342, "81441b797125355412e0294a5e5d10c399e4cd9bf1a296eb921fbcb6e586357d")
REVIEWED_RECTANGLE_SLOT_STORES = {
    0x7131F0: {0x49CB7D: 0x49D540, 0x49CBC4: 0x49D370},  # Half-opacity blend is packed-only.
    0x7131F4: {0x49CBA5: 0x49E060, 0x49CBEC: 0x49E060, 0x49CC38: 0x49DD60},
    0x7131F8: {0x49CB91: 0x49D9A0, 0x49CBD8: 0x49D8E0, 0x49CC24: 0x49DA90},
    0x7131FC: {0x49CB6A: 0x49D270, 0x49CC06: 0x49D1E0},
    0x713200: {0x49CBAF: 0x49E3C0, 0x49CBF6: 0x49E3C0, 0x49CC42: 0x49E380},
    0x713204: {0x49CB87: 0x49D770, 0x49CBCE: 0x49D6F0, 0x49CC10: 0x49D680},
    0x713208: {0x49CB9B: 0x49DC70, 0x49CBE2: 0x49DBB0, 0x49CC2E: 0x49DB20},
    0x71320C: {0x49CB8C: 0x49D770, 0x49CBD3: 0x49D6F0, 0x49CC1A: 0x49D880},
}
# The sites below are the address operands, including every read and store.
REVIEWED_RENDERER_SELECTOR_REFERENCES = {
    BITMAP_GLYPH_DRAW_SLOT: (BITMAP_GLYPH_SELECTOR, (
        0x43F1D4, 0x43F1E0, 0x43F6CB, 0x43FB93, 0x43FC44, 0x43FCAF, 0x440820,
    )),
    0x7131F0: (RECTANGLE_RENDERER_SELECTOR, (0x49CB7F, 0x49CBC6, 0x49D291)),
    0x7131F4: (RECTANGLE_RENDERER_SELECTOR, (0x49CBA7, 0x49CBEE, 0x49CC3A, 0x49D1AB)),
    0x7131F8: (RECTANGLE_RENDERER_SELECTOR, (0x49CB93, 0x49CBDA, 0x49CC26, 0x49D0BF, 0x49D0E1)),
    0x7131FC: (RECTANGLE_RENDERER_SELECTOR, (0x49CB6C, 0x49CC08, 0x49CEFB)),
    0x713200: (RECTANGLE_RENDERER_SELECTOR, (0x49CBB1, 0x49CBF8, 0x49CC44, 0x49D1D1)),
    0x713204: (RECTANGLE_RENDERER_SELECTOR, (0x49CB88, 0x49CBCF, 0x49CC12, 0x49CF7F, 0x49CFA1)),
    0x713208: (RECTANGLE_RENDERER_SELECTOR, (0x49CB9D, 0x49CBE4, 0x49CC30, 0x49D15F, 0x49D181)),
    0x71320C: (RECTANGLE_RENDERER_SELECTOR, (0x49CB8D, 0x49CBD4, 0x49CC1C, 0x49D01F, 0x49D041)),
    0x975D2C: (WALL_RENDERER_SELECTOR, (0x430CEA, 0x430D9B, 0x47441F)),
    0x975D30: (WALL_RENDERER_SELECTOR, (0x430CD6, 0x430D87, 0x475A63)),
    0x975D40: (WALL_RENDERER_SELECTOR, (0x430CCC, 0x430D7D, 0x4824B6)),
    0x714C64: (CIRCLE_RENDERER_SELECTOR, (0x4B0B49, 0x4B0B63, 0x4B0BAD)),
    0x714C68: (CIRCLE_RENDERER_SELECTOR, (0x4B0B3F, 0x4B0B59, 0x4B0BB7)),
    0x6F7C34: (CURSOR_RENDERER_SELECTOR, (0x48B2CA, 0x48B2E9, 0x48C26A, 0x48C38A)),
    0x6F7C40: (CURSOR_RENDERER_SELECTOR, (0x48B2C0, 0x48B2E4, 0x48C274, 0x48C394)),
}
REVIEWED_RENDERER_WRITE_SLOTS = (
    0x5ACD3C, 0x5ACD40, 0x973F1C, 0x973F54, SPRITE_PIXEL_READER_SLOT,
    0x973F60, 0x973F84, 0x973F8C, 0x975D48, *REVIEWED_RENDERER_SELECTOR_REFERENCES,
)
GAME_LOOP_IDLE_CALLBACK = 0x43DE10
GAME_LOOP_CALLBACK_EXIT = 0x43E898
GAME_LOOP_CALLBACKS = {
    0x43DDF0: ("game_tick_callbacks", 0x69BA98, 0x43E30C),
    0x43DE20: ("client_idle_draw_callbacks", 0x69BAA0, 0x43E363),
    0x43DE40: ("main_loop_callbacks", 0x69BA9C, 0x43E37B),
}
WINDOW_PROCEDURE_DISPATCHES = {
    0x46B4A9: ("message", 0x178, (0x46B490, 0x46B4B3, "3f2ee1c17402a3ca6c1e2a08c3079b2936db3c4750ddac7bc1067c4de095dec9")),
    0x46B4D9: ("input", 0x174, (0x46B4C0, 0x46B4E3, "065a0a30834047079156527e0e45a6fa6f4d7649cab7e5579cdba545783937b9")),
}
OPTIONS_AUDIO_CHECKBOX_SCREENS = {
    "main_menu": (
        (0x4AA6B0, 0x4AA9B9, "3333dc6827e330f6e9722001f2246dd3d30536c2a9d5c59460ca325fb5703f85"),
        (0x4AABE0, 0x4AB0C0, "f56123fc6b7c572445663fe5dcf2670e6244e848dab67175ed047b236fcce421"),
        0x4AA6BF, (0x4AA7D9, 0x4AA89B, 0x4AA95D),
    ),
    "in_game": (
        (0x4ADAD0, 0x4ADEEC, "71e3cf9828f56ff46f945cc270cdac1f8020ae5abbe6bec7edb9fdb4230151c0"),
        (0x4ADF30, 0x4AE31B, "1fa06fe1e443ff9ca0776f222d172b6b0d299413b13e6018b01d7ce3066cc77a"),
        0x4ADAD8, (0x4ADB95, 0x4ADC56, 0x4ADD17),
    ),
}
# The property tables use 8-byte name/parser rows. Effect parameter parsing
# selects the third word of a 12-byte name/effect/parser row.
MODIFIER_PARSER_DISPATCHES = {
    0x41246C: (0x4123BA, 0x412462, (0x412380, 0x412482, "1e4e4390447d98516c02aad4758ebd25f02d414bff0f4af42f86523b5e04e2f3")),
    0x41255E: (0x4124CA, 0x412554, (0x412490, 0x412574, "cf176d01fd8d4046cb4e28311bda105a934520a022508bd18b8e8bf5489e12fc")),
    0x41264E: (0x4125BA, 0x412644, (0x412580, 0x412664, "fd649ffaf34e6d6efd03b5da1a3bf24cbc9fccaebf054958de416996a9f762f4")),
    0x412720: (0x4126AA, 0x412716, (0x412670, 0x412736, "1f60ce59d055f2cc4a0a3560952d558a0a8438f3825105302983412a24dc75ae")),
    0x412C2D: (0x412BCB, None, (0x412AE0, 0x412C5F, "49eaffc0ae79293fdf5e28f9da7bf81d8607b0832194de368cec1024d66b1573")),
    0x412E99: (0x412E30, None, (0x412D40, 0x412EC9, "8a94728d47431931e501966dcfa2605ad9d85bdeb8b61546e80e46830fa36c51")),
    0x413029: (0x412FC0, None, (0x412ED0, 0x413059, "839dc675f3b542a0cbfc87481e1e4768f9f8d1aeb525618094813c964ad400bc")),
}
# The first cdecl argument is the modifier whose field supplies the target.
# The damage callback pushes it before one intervening stack spill.
MODIFIER_EFFECT_DISPATCHES = {
    0x415C59: ("defend_item_armor", 0x4C, 0x415C46, None, (0x415C00, 0x415C70, "f34af7f913929977ebcd6b9c0a911ec406377a07658d4726a9b647cf2d8d6581")),
    0x4E0442: ("grip", 0x58, 0x4E042D, None, (0x4E03F0, 0x4E047B, "919c3f4fb8031a9ebf9aebea590e0d6e0f6e5c4db0070ed4b09e5621c30cefa5")),
    0x4E1383: ("defend_damage", 0x4C, None, 0x4E137E, (0x4E1320, 0x4E13AF, "c857c754eeebeb65ee2d447c562dc9df0d30cb103810f738f4dc120d9a2736df")),
    0x4E13E4: ("attack_pre_damage", 0x40, 0x4E13D4, None, (0x4E13B0, 0x4E13FC, "c2634c355fc4cabb596c5e9d110cc6b4378e51a02fa8ff8c5c0f48399b1cb75a")),
    0x4E15C5: ("defend_weapon_durability", 0x4C, 0x4E15B0, None, (0x4E1560, 0x4E164F, "01c730b421118d38a403bdbca258ca82073521b056656a9c84a629fb038d13fa")),
    0x4E171E: ("defend_equipped_durability", 0x4C, 0x4E1709, None, (0x4E16D0, 0x4E17A5, "b2ad08c5146362def8b854c2da72e48b202c3ba611a005c7530c3213551f6748")),
    0x4F301A: ("engage", 0x70, 0x4F3010, None, (0x4F2FF0, 0x4F302A, "b400dac22059a2212882af093a60234e54628b64155d153287b99d9ad2c5ab34")),
    0x4F305A: ("disengage", 0x74, 0x4F3050, None, (0x4F3030, 0x4F306A, "28028510619d12f513ec878bd3c23b7629a07eb283a5edb1ad2b72a871dd46a2")),
    0x4FA4CE: ("periodic_update", 0x64, 0x4FA4C3, None, (0x4FA490, 0x4FA4E7, "5ab9dcbf90088b250e573d583d580a550a25886bca434b1f4c3fc54a3c643b52")),
    0x4FA561: ("inversion", 0x58, None, None, (0x4FA4F0, 0x4FA58F, "8bf018e2ff189e5e4f3725004765a960730e7b8d0748a27f6c5a148c0e6967c2")),
    0x538317: ("attack_pre_hit", 0x34, 0x538307, None, (0x538290, 0x53832F, "49d2ccb16f1678112500f58848bfaa5c23f61a98fdde354c9cfe9c821eb1e9a5")),
    0x538871: ("attack", 0x28, 0x538864, None, (0x538840, 0x538889, "d65a8817ac550bebdb5b8f19912da8a24f0fec1fbe5acdaf33cf82b4bc4173ff")),
    0x539F94: ("projectile_speed", 0x28, 0x539F83, None, (0x539F40, 0x539FAC, "b68729483fc60dfc460772773d7ca1a06f7ee6a62195f7d319ef47c306dc099a")),
}
MODIFIER_EFFECT_TARGET_GUARDS = {
    0x4E0442: (0x4E042D, 0x4E0430, 0x4E0480, ()),
    # The inversion call reloads the field after the owner search. The
    # complete owner search reads links and flags and performs no writes.
    0x4FA561: (0x4FA534, 0x4FA53B, 0x4E03D0, (
        (0x4EC580, 0x4EC5A6, "7e7580cf0eb5c57ba46812b911b2fd4fa3224fc26ee646d777e207b350e91859"),
    )),
    0x539F94: (0x539F83, 0x539F86, 0x4E09B0, ()),
}
MODIFIER_EFFECT_TABLES = {
    0x28: 0x58D8A8, 0x34: 0x58D8A8, 0x40: 0x58D8A8,
    0x4C: 0x58D980, 0x58: 0x58D980, 0x64: 0x58D9E0, 0x70: 0x58DA20, 0x74: 0x58DA20,
}
# These table indexes are formed from the selected state, window item, or
# configuration key. The source register can differ from the LEA destination.
GAME_INDEXED_DISPATCHES = {
    0x41E266: ("westwood_service_state", 0x59531C, X86_REG_EDI, 0, 1, (
        (0x41E210, 0x41E2C7, "4e59a84820360b80e70359a087e3f746503f8abc5bc6410093a1e33007a49ae0"),
        (0x41E2F0, 0x41E2F6, "59f5eb293a7c511910a8dbcfccd0bd831c6adccb126ed64e6bb9c231c3d041fa"),
    )),
    0x448366: ("westwood_roster_action", 0x5A1920, 0, X86_REG_ECX, 4, (
        (0x448340, 0x448379, "8495cb4ab4e4b268410f2c80a30c90f8386ee7360be2c59a6c927675da25b6aa"),
        (0x447882, 0x4478C4, "840655c85f60d7108766d16fa58d0c0f367314d21e9314db710671a21fe7a8bc"),
    )),
    0x4A7E54: ("game_config_key", 0x5B0F98, 0, X86_REG_ECX, 4, (
        (0x4A7DF0, 0x4A7E67, "31fd1353fea88a106d375d53477a0240a5341f538230f8fac1a8747d81c4fa82"),
    )),
}
THING_ATTRIBUTE_DISPATCH_WINDOW = (0x44CE00, 0x44CEEB, "946fe420609b7ae0338d215e0064a4eff29afbc52bfcee1ffb5c53ce73545581")
CONSOLE_LEAF_DISPATCH_WINDOW = (0x443A20, 0x443BE2, "af3a410910503e75ace29851b703b5430c4d8bd758a9457b41340c97d91ba0d1")
PENDING_PACKET_DISPOSAL_SLOT = 0x656EB4
PENDING_PACKET_DISPOSAL_REFERENCES = (0x420831, 0x420851, 0x4208E0, 0x4208F1, 0x42090E)
PENDING_PACKET_QUEUE_INITIALIZER = (0x420890, 0x4208E6, "1df04b09c729760d7b5d08151a0e867eba16c7175e82a200c0a51246b5299104")
PLAYER_PACKET_QUEUE_ALLOCATIONS = (0x40EA10, 0x40EA65, "7dc6c28c94d06af66920a239a75c368a0b142a1277125b799bd9a1a63e9c497d")
PLAYER_PACKET_QUEUE_ALLOCATION_CALLS = (0x40EA1A, 0x40EA36, 0x40EA56)
PENDING_PACKET_DISPOSAL_DISPATCHES = {
    0x42084F: ("clear_pending_packet", (0x420830, 0x420882, "0bf6246bedea1e17365c3c61e9c799bb01b442fc58a4f79295c1e3f379dfdafd")),
    0x42090C: ("release_pending_packet", (0x4208F0, 0x420931, "0e75dd7d3634beb339fa191b41815d3f97a008ef0299ad15771242673d5eade7")),
}
# These wrappers pass the drawable after the viewport. The explicit push
# locations cover immediate viewport addresses and intervening position writes.
DRAWABLE_RENDER_WINDOWS = {
    (0x4625D0, 0x4626B8, "b2a035027a4dd473573bea0189e833107c74710c8ab4e7da1dc77710307bc0ce"): (
        (0x462676, 0x462670, "alternate_weapon_slot"),
    ),
    (0x4643B0, 0x46476B, "01a9dbcd7cd94fa224e37e58cd2a2c60c08b9d2d2153d52acb6f7b56f556e21c"): (
        (0x4645E4, 0x4645D5, "inventory_tray_item"),
    ),
    (0x465D50, 0x465DD9, "6e48aa7081ae5065b3c17e3c587d5991e7074cc8312db53f1ed6644cf16ad2d4"): (
        (0x465D91, 0x465D7B, "current_weapon_slot"),
    ),
    (0x471A80, 0x471B89, "5e22aa2a4b285fbd9ea212c49805d19645c26c9dcd2b1078cd105d117993f454"): (
        (0x471AE9, 0x471AE3, "potion_bottle_slot"),
    ),
    (0x475810, 0x475F02, "adf5f4f166b8e6b796ebc39b4b01cbeadf1229858ada71a15ace87aec3e0ba64"): (
        (0x475D55, 0x475D53, "world_scene"),
    ),
    (0x475F10, 0x475FDC, "735231c076524e0017c7249cea812b5e59a0342ba61ec091ccf3879ad1d5586a"): (
        (0x475F58, 0x475F4C, "pre_wall_sprite"),
    ),
    (0x475FE0, 0x476078, "2de40fdd9ab5efc5bb6c8556f3067a43b06a2a36cf22b924eea54198707d0fbc"): (
        (0x47601D, 0x476011, "overlay_sprite"),
    ),
    (0x477830, 0x477A2E, "cc754853301771a49ca2c6a4520e423a69a40592b724a281aa0f1588893cc867"): (
        (0x4778B3, 0x4778B1, "cursor_item"),
    ),
    (0x478C80, 0x478E4D, "b36520087f06dbb8c04882ef7bd3d526105b180028d8a01aa369d644bc0c4f52"): (
        (0x478D53, 0x478D4D, "shop_stock"),
    ),
    (0x495BF0, 0x495CF7, "557931f8fb184ce68f7ffd5b8bd8a01651d480e725f86235e67dd208807ba152"): (
        (0x495C91, 0x495C8C, "sprite_trail"),
    ),
    (0x499810, 0x499879, "5082d2f8cc9c94b58199454a39e1ed7df1f63e669019644551064c94fa77913a"): (
        (0x49986C, 0x49986A, "reflective_shield"),
    ),
    (0x4AFEB0, 0x4B0016, "ca5be3206c9728dc4c91982a463b74d2da8e3d47a6326490a5982308926098be"): (
        (0x4AFF45, 0x4AFF43, "particle_sprite"),
    ),
    (0x4B7D00, 0x4B7EE0, "498fb2bf3237c73d603b6e33450dc612fc778db4f988ece81acbceeaff5ef78b"): (
        (0x4B7EC4, 0x4B7EC2, "summon_subject"),
    ),
    (0x4B8270, 0x4B895D, "b37bfd7d1170077857580a1eacbda9b69a1781500b5e651833d685747da63f7b"): (
        (0x4B841C, 0x4B841A, "player_flag"),
        (0x4B8843, 0x4B8841, "player_spinning_skull"),
        (0x4B88F0, 0x4B88EE, "player_spinning_crown"),
    ),
    (0x4C0D00, 0x4C111A, "2b41b409303ea100698b74e3da73b58dfd14bfe1f4308da7bd010e96dd3c1a4b"): (
        (0x4C0F34, 0x4C0F2E, "trade_first_side_item"),
        (0x4C104F, 0x4C1049, "trade_second_side_item"),
    ),
}
NPC_OVERLAY_DRAW_WINDOWS = (
    (0x4B9050, 0x4B9467, "f5d3eb7b66c8b8cec76784cf0b1f1e1e3d34a075491a57511650bbe387ac545c"),
    (0x437250, 0x437256, "5ed6bee719b37b1dc7f27017a0096424d282ed4097010e6d3bff67ef5ef5d73d"),
)
NPC_OVERLAY_DRAW_SITES = {
    0x4B936C: (0x4B935F, 0x4B9360, "npc_spinning_skull"),
    0x4B93E8: (0x4B93DB, 0x4B93DC, "npc_spinning_crown"),
}
DRAWABLE_UPDATE_WINDOW = (0x49BD70, 0x49BDC7, "41e75cd30ae82610083c054c7cecfa0546b396eb9e1c383986f3e11baf962ff8")
DRAWABLE_UPDATE_SITES = {
    0x49BDA3: (0x49BD94, 0x1D0, "primary_update"),
    0x49BDB8: (0x49BDAC, 0x1CC, "secondary_update"),
}
PARTICLE_CALLBACK_WINDOWS = {
    (0x431720, 0x431767, "9944013931642853e9034f7961db0de7f3e1c54329cdfb219981c663cdaab902"): (
        (0x431759, None, 0x00, 0x43174A, "draw_screen_particle"),
    ),
    (0x4AF060, 0x4AF0ED, "f9c6f640489c6b1228c696111bfc2926c28ab034aa9fb8af98784a586f389947"): (
        (0x4AF0C9, None, 0x84, None, "expire_rising_white_particle"),
    ),
    (0x4AF200, 0x4AF29E, "db7d4c8685793a5ffa89b6a1e303365a41bbfcc890a0f51f729eeb6aceb8bfb7"): (
        (0x4AF274, None, 0x84, None, "expire_oscillating_particle"),
    ),
    (0x4AFD40, 0x4AFE20, "ffc9f8a261c8bc1a783c0d8720bb9d1ad82120f0ca6b7837f9b11efd7cfb57a1"): (
        (0x4AFD8E, 0x4AFD86, 0x7C, None, "draw_pooled_particle"),
        (0x4AFD9E, 0x4AFD93, 0x80, None, "update_pooled_particle"),
        (0x4AFDF2, None, 0x00, None, "emit_particle"),
    ),
    (0x4AFE80, 0x4AFEAF, "efcb65b1db2e4725cca4e1d3dc0dbca26c48821c8dd3cc1355eea18e74fd2a56"): (
        (0x4AFEA4, 0x4AFE9C, 0x7C, None, "draw_particle_linked_to_sprite"),
    ),
    (0x4B0020, 0x4B01A0, "3b84f4fb48fe4f60524a5b78ecaeb94a02687728e4c6194cd19395932bd8f575"): (
        (0x4B015D, None, 0x84, None, "expire_default_particle"),
    ),
}
# Frame depth is the distance from the source register to the return address.
# For a register call, it applies at the target load, before forwarding values.
FORWARDED_CALLBACK_WINDOWS = {
    SPELL_DURATION_CREATE_WINDOW: (
        (0x4FED15, 0x4FEC92, X86_REG_ESP, 16, 6, "create_duration_spell"),
    ),
    (0x44DAB0, 0x44DB24, "a41181071df60ca9054a457060b80746c38d6ca3b50f3a798b4f5b92d3bd7a8a"): (
        (0x44DAC7, 0x44DABF, X86_REG_ESP, 4, 2, "complete_fade_in_while_world_draw_is_suppressed"),
    ),
    (0x426F40, 0x426FEF, "60676e459132a671411c1c48537bca3f5904e3ecca2823dea184f26abd109ed4"): (
        (0x426FCE, None, X86_REG_ESP, 20, 3, "map_section_read_override"),
    ),
    (0x420A60, 0x420A8F, "8bbb0274e5d23024e5cc0855d0c32d0c7096d0fa661a538f3bb0fd14d3bae2ab"): (
        (0x420A7C, 0x420A71, X86_REG_ESP, 12, 1, "pending_packet_visitor"),
    ),
    (0x420B70, 0x420BB3, "ee8e5cf877c0d53fb849d084fb170cce14936cc4636654be901aae016ee8560b"): (
        (0x420B8D, 0x420B71, X86_REG_ESP, 4, 2, "pending_packet_predicate"),
    ),
    (0x414690, 0x4147DB, "bfc5160354515fa1d6115ce74a85a0e3f2745b28e5f93008abb6819efc4b2859"): (
        (0x4146B2, None, X86_REG_ESP, 0x20C, 1, "read_startup_local_calendar"),
    ),
    (0x426600, 0x426641, "bf0d6e2f9967118078408fa3c84b5a32580d938839d6da193a4118e1a3a5aece"): (
        (0x42662A, 0x426605, X86_REG_ESP, 4, 1, "balance_entry_visitor"),
    ),
    (0x49AB00, 0x49ABE4, "ddd75fe18e6b7fe6ee9e099e5ca07ca739cdfb2bfdf815eb562fd3da992b92ff"): (
        (0x49ABB9, None, X86_REG_ESP, 40, 1, "drawable_rectangle_visitor"),
    ),
    (0x4AF690, 0x4AF85E, "1a99e4c8c33485769f75ead5976bd8134f21858dc54208bdeba90ebd73b81138"): (
        (0x4AF7C0, 0x4AF766, X86_REG_ESP, 48, 1, "indexed_sprite_pixel_visitor"),
        (0x4AF7FE, 0x4AF766, X86_REG_ESP, 48, 1, "word_sprite_pixel_visitor"),
    ),
    (0x4BEDE0, 0x4BEFF7, "60f0f8453d2aa1d2699b2b13f776cd4c10e3fb7125c1bb42bebf0383e91e6fd4"): (
        (0x4BEFCB, 0x4BEED6, X86_REG_ESP, 80, 6, "plasma_segment_visitor"),
    ),
    (0x50BA00, 0x50C306, "f63f49844105e6946e8263443779acdfb1345e18e8b74f8f77cfe694d29439e1"): (
        (0x50BABC, 0x50BAA9, X86_REG_ESP, 0x68, 4, "test_path_start_cell"),
        (0x50C160, 0x50C151, X86_REG_ESP, 0x68, 4, "test_path_neighbor_cell"),
        (0x50C1CB, None, X86_REG_ESP, 0x74, 4, "filter_path_cells_after_search"),
    ),
    (0x56624F, 0x56641D, "4877db96dc3695decb9416d6414e8c63fd81de6b412f459a13e4ed5113790bf9"): (
        (0x5662F4, None, X86_REG_EBP, 4, 3, "sort_lower_partition_compare"),
        (0x566306, None, X86_REG_EBP, 4, 3, "sort_upper_partition_compare"),
    ),
    (0x5663A3, 0x5663F1, "e9602fb435ba6e492a49997a9809e95763bc31dcb8f36acdd7a1bdd6620b72de"): (
        (0x5663C7, None, X86_REG_EBP, 4, 3, "sort_small_partition_compare"),
    ),
    (0x56641D, 0x5664A9, "c38e4f763ca04033cae65eb55f9ef305c9c7af1cec7e720f6bfdcffaa62a5ff7"): (
        (0x56645A, None, X86_REG_EBP, 4, 4, "binary_search_middle_compare"),
        (0x566499, None, X86_REG_EBP, 4, 4, "binary_search_final_compare"),
    ),
    (0x569BC0, 0x569C0C, "6e641eb7e7bdd839eacded7da6f83a26a12a834c64e67bd75e4e5426a5257e5e"): (
        (0x569BE5, 0x569BD1, X86_REG_EBP, 4, 0, "cpp_unwind_with_establisher_frame"),
    ),
}
# The fade layer uses a pointer to the second word of each slot. Offsets
# in the call operand are therefore four bytes below the record offsets.
PRESENTATION_RECORD_CALLBACK_WINDOWS = {
    (0x44D9F0, 0x44DA5C, "29a5d055d8c84a21e4b489ec70f7b9eb00074989b1dea5009bb53d9acca030bd"): (
        (0x44DA28, None, X86_REG_EDI, 0x14, 0x18, "draw_fade_slot"),
        (0x44DA4F, 0x44DA40, X86_REG_EDI, 0x10, 0x14, "complete_elapsed_fade"),
    ),
    (0x44DF90, 0x44DFCC, "cb7b5a7d0d32d62353a02bf34200557aa863203f2a091c49ce92faed07c563a3"): (
        (0x44DFBB, 0x44DFAF, X86_REG_ESI, 0x14, 0x14, "complete_stopped_fade"),
    ),
    (0x4BE640, 0x4BE6CD, "239c3d9977c52e6ddbb8cf401f52eb7fc887543b4aee1c323a95e383c71248a7"): (
        (0x4BE6BE, 0x4BE6B7, X86_REG_ESI, 0, 0, "complete_one_shot_image_animation"),
    ),
}
# The original focus registrations push the callback immediately before the
# kind, including the mouse path which sets a flag before the CALL.
FOCUS_REGISTRATION = (0x42EBB0, 0x42ED1D, "930d3609e813793a021bb07c79af52bb8522273ae1c4f2d7eae141584884759a")
FOCUS_REGISTRATION_KIND_PUSHES = {
    0x41392E: 0x41392C, 0x413941: 0x41393F, 0x4301FC: 0x4301FA,
    0x43E991: 0x43E98F, 0x43E9A4: 0x43E9A2, 0x47DA47: 0x47DA3B, 0x47DA5A: 0x47DA58,
}
FOCUS_DISPATCH_WINDOWS = {
    (0x42ED20, 0x42ED68, "a53d0836597b487f30698312ea8ee470c28c3f1dd1b4323e24301d3d3de0e132"): (
        0x42ED52, 0x68C73C, 0x68C744, 1, "window_focus_gain",
    ),
    (0x42ED70, 0x42EDBE, "272483d673d6a6fc5365db89c8dd1aa9444386321f1363f2940277cf9f87e9d0"): (
        0x42ED9E, 0x68C740, 0x68C748, 2, "window_focus_loss",
    ),
}
SCREENSHOT_CALLBACK_WINDOWS = (
    (0x46D750, 0x46D826, "5190da4bacc2597fbe15944ac34eea2af9db3fdd2d5929a36729ef508edecfa0"),
    (0x46D830, 0x46D945, "23ec366df5f40458b478cd574c6623d8ff50684cb6a27f70ebe5b11893271e03"),
)
CURSOR_RUN_DISPATCH_WINDOWS = {
    (0x48C200, 0x48C317, "8332cdfda288553a749791cdd9dbf76c817d79c23a5e347fadcc0eab16a52991"): (
        0x48C2E1, 0x48C278, (0x48B2C8, 0x48B2BE), "draw_packed_cursor_run",
    ),
    (0x48C320, 0x48C420, "849eca6bb0e6695cd715874146504fc6f72099c458c6a810ea6faddace293c5f"): (
        0x48C3F3, 0x48C398, (0x48B2E8, 0x48B2E3), "draw_indexed_cursor_run",
    ),
}
# The initialized pointer is advanced by the row stride in the verified
# caller. The map writer copies the initial table address before advancing.
SECTION_TRANSFER_LOOPS = {
    0x41A1D4: ("write_server_save", (0x41A140, 0x41A22E, "d75f27925c22fea7160c7d28608cca9c23482c07ac6dfebb06c7a5681452ea44"),
               0x41A1B9, None, 0x41A1EB),
    0x41A298: ("append_client_save", (0x41A230, 0x41A2E0, "5c18daabbc767092d843a999d7329e91ce2fe9211ef40a408db73828e117a2d3"),
               0x41A281, None, 0x41A2AB),
    0x41CF49: ("write_client_save", (0x41CEE0, 0x41CF94, "b04c631ba7215c91c05ac4964dd1f5614fd48e04475f45654cd7ceb8c1aa34ec"),
               0x41CF27, None, 0x41CF5D),
    0x426E6F: ("write_map", (0x426E20, 0x426E9B, "ed2072a56ac91a9f9ab14ddb96707d83daaa44270301d024fc874551cead0255"),
               0x426E31, 0x426E36, 0x426E81),
}
SAVE_PREVIEW_TRANSFER_WINDOW = (0x41A000, 0x41A139, "baafe597cf6371082a3c3c48007a204c4746e9817ac8b607fb8c20890a7e5502")
CLIENT_SAVE_LOAD_TRANSFER_WINDOW = (0x41A480, 0x41A587, "fa07af83ecb3eff0a26c072b7cc81c2984548e4affee596f052a62ac6565cdf3")
# The preview reads the second record in the client table. The full reader
# searches by section ID, then multiplies the selected record index by 12.
CLIENT_SAVE_TRANSFER_COLUMN = 0x594A88
CLIENT_SAVE_PREVIEW_TRANSFER = 0x41A0AA
CLIENT_SAVE_LOAD_TRANSFER = 0x41A52E
CRT_GLOBAL_CALLBACK_WINDOWS = {
    (0x40274C, 0x402771, "78c1b07f209c702cd664c5ea6e4ac4e4ce0581288bb4241075e6280f7bc1d55f"): (
        (0x402768, None, 0x587244, "fatal_error_exit"),
    ),
    (0x402A1B, 0x403148, "c3ae99d1685ec24e765e18dbadebf516ae2c40762f24b7e90247d573e4cc32db"): (
        (0x402DBB, None, 0x587A58, "format_float_for_wide_printf"),
        (0x402DDC, None, 0x587A64, "force_decimal_point_for_wide_printf"),
        (0x402DF4, None, 0x587A5C, "trim_float_zeros_for_wide_printf"),
    ),
    (0x403724, 0x403751, "fd4c94977ed2559fedd40b64a4452c75408e4ecaddb6445d7216a0c91edf2d65"): (
        (0x40372D, 0x403724, 0x5D2938, "initialize_floating_point"),
    ),
    (0x404044, 0x40407D, "7f4707ac87a9509d13863efd35a74186a3790a3fd957158a768e654435cc5cb6"): (
        (0x40406F, 0x404065, 0x5D48FC, "runtime_error_banner_hook"),
    ),
    (0x40473A, 0x404E5B, "a4a357833d8b4cba930b01e63d07074d59e93dd8fbaf2567a9706bd382c9662c"): (
        (0x404AE4, None, 0x587A58, "format_float_for_narrow_printf"),
        (0x404B05, None, 0x587A64, "force_decimal_point_for_narrow_printf"),
        (0x404B1C, None, 0x587A5C, "trim_float_zeros_for_narrow_printf"),
    ),
    (0x405615, 0x405630, "5d200ed17715f82d43cd782c3d0367efab16af8fe90fe65797103c6c03e73364"): (
        (0x405622, 0x405615, 0x5D4908, "allocation_failure_hook"),
    ),
    (0x567CCD, 0x567D60, "bef320aa33c4145e981b50ae31839e7e742edd04aaeb498cce212a4b23af08c1"): (
        (0x567D18, 0x567D0F, 0x5D293C, "thread_entry_hook"),
    ),
    (0x567D60, 0x567D9F, "b5ec84e70138d92f19b70bdf4f66a06ac6c1096713e811de4b01c5245d49b383"): (
        (0x567D69, 0x567D60, 0x5D2940, "thread_exit_hook"),
    ),
    (0x569348, 0x56939E, "55fbcb6cb1fc3f30f213a24c41ab9319c331942449743b40b914240fe698ca22"): (
        (0x569381, 0x569371, 0x5D2980, "cpp_termination_handler"),
    ),
    (0x56A20C, 0x56AC31, "99f7bf12917d10e03e2eb1474db14a4a383428289899d8f6e0248afd800534e2"): (
        (0x56A63C, None, 0x587A60, "store_scanned_float"),
    ),
    (0x56C310, 0x56C356, "bbabf6b781c749c5d6381af575810ad0425462b6c3d28277bd8ecfa807f802c5"): (
        (0x56C348, None, 0x83AAF4, "previous_unhandled_exception_filter"),
    ),
}
CRT_ARRAY_CALLBACK_WINDOWS = {
    (0x403773, 0x403818, "2b00cf84b3ba21f3344cbdf23a38a15d84fc03b1a340ceb60ab0454d5f3fb912"): (
        0x4037CA, 0x4037C4, "registered_exit_callback", {"begin_slot": "0x0085CB70", "end_slot": "0x0085CB6C", "order": "reverse"},
    ),
    (0x40382A, 0x403844, "614c2d6418a410ec481cd0421a3de459f2e61b3861c7e2b7906f555cc009c801"): (
        0x40383B, 0x403835, "runtime_callback_range", {"begin_argument": 0, "end_argument": 1, "order": "forward"},
    ),
}
CRT_THREAD_RECORD_CALLBACKS = {
    0x566668: (0x68, "translate_structured_exception",
               (0x5665E9, 0x56669F, "a3eafa46e1be1248826b0dd167d82faed70e3c8ad6f5bd3ef6212fdc5e230a4f")),
    0x567D21: (0x48, "thread_start_routine",
               (0x567CCD, 0x567D60, "bef320aa33c4145e981b50ae31839e7e742edd04aaeb498cce212a4b23af08c1")),
    0x569327: (0x60, "thread_termination_handler",
               (0x5692E7, 0x569348, "8160b994eb3402a73e527e74bf07abb924608d502db9ad830ee7d4879dc2cd06")),
}
# SEH3 rows hold the previous scope index, filter, and handler (or cleanup).
CRT_SEH3_SCOPE_DISPATCHES = {
    (0x4024B6, 0x40251E, "19074a9900fef3cec062876f7ec2904e54e7cea6821ea69434b30d0d7479635d"): (
        (0x40250A, X86_REG_EBX, X86_REG_ESI, 8, "unwind_scope_cleanup"),
    ),
    (0x40256C, 0x402629, "b27700a81fe037095e96d7cf8dd73d8494d36db5cd578edede6e0bb2495407d5"): (
        (0x4025B3, X86_REG_EDI, X86_REG_ECX, 4, "evaluate_scope_filter"),
        (0x4025EF, X86_REG_EDI, X86_REG_ECX, 8, "enter_selected_scope_handler"),
    ),
}
CRT_SIGNAL_DISPATCHES = {
    (0x403204, 0x403386, "3ed18fdab1c521f0021087a40675a99b9c2f897964283e6dab61019265d7810b"): (
        (0x403355, "raised_floating_point_signal", ["signal", "floating_point_reason"]),
        (0x40335E, "raised_signal", ["signal"]),
    ),
    (0x403844, 0x403982, "da8427da10a2ab5cfd5e8e6504098a6f0a940a4c3fea9b557d8817733adb3827"): (
        (0x403958, "windows_floating_point_signal", ["signal", "floating_point_reason"]),
        (0x403967, "windows_exception_signal", ["signal"]),
    ),
}
CRT_CPP_TAIL_DISPATCHES = {
    (0x5664A9, 0x5664D6, "b49041c40c906d03627285a28e73db85a5aa2afb30c781c280caed2ef99391b4"): (
        0x5664D4, {"callback": "resume_cpp_catch", "callback_argument": 0, "exception_frame_argument": 1},
    ),
    (0x5664DD, 0x5664E4, "ccbf196d9aacc84670c54b300822f455a21100f68e6b748f305d03175df37b65"): (
        0x5664E2, {"callback": "destroy_cpp_exception_object", "this_argument": 0, "callback_argument": 1},
    ),
    (0x5664E4, 0x5664EB, "ccbf196d9aacc84670c54b300822f455a21100f68e6b748f305d03175df37b65"): (
        0x5664E9, {"callback": "copy_cpp_exception_object", "this_argument": 0, "callback_argument": 1},
    ),
}
CRT_TRANSLATOR_FRAME_WINDOW = (0x56669F, 0x566714, "fb5c0175f48cd31ea5590a7480a1284ed2606540d8d9eda8772d01a930f41513")
CRT_TRANSLATOR_HANDLER_INSTALLATION = 0x5665F6
CRT_TRANSLATOR_CONTINUATION_STORE = 0x566625
CRT_TRANSLATOR_CONTINUATION = 0x566671
CRT_CPP_COMPATIBILITY_WINDOW = (0x56939E, 0x569439, "390366b722957c672688dffa7db3c657259255fa293ca514e92d30cbe480a285")
CRT_PROCESSOR_FEATURE_WINDOW = (0x5688FB, 0x568924, "3f72924ad56a7a4ac8ffaec883c2acccc762091c2df64402c7220251d5df3cef")
CRT_X87_OPERAND_CLASS_TABLE = 0x5D29AC
CRT_X87_OPERATION_DISPATCHES = {
    (0x569E50, 0x569EB7, "276d1c1d40316db9d2da2a631c6cd746b35fe67ef4e509eaf958a16aff4719aa"): (0x569EB5, 1),
    (0x569EB7, 0x569F43, "e60e3d1a5308dbad9f5bc3e55f76b45b732735f966e7ba20bd77d0fc7a4d078d"): (0x569F41, 2),
}
CRT_FLOAT_FORMAT_INSTALLATION = (0x565D1D, 0x565D55, "8e9ce72dc19dbd0af34330d245bc74258dd71932775c9ec9b7487b5a705bd601")
CRT_FLOAT_FORMAT_STORES = {
    0x565D22: None, 0x565D2C: 0x565D1D, 0x565D31: None, 0x565D3B: None,
}
CRT_ERROR_DIALOG_WINDOW = (0x4066EE, 0x406777, "c622b5e60e1b9991506482889dd3ce5ab7747684108463ebf56b4b34ace87ffa")
CRT_ERROR_DIALOG_LIBRARY = 0x4066FB
# Invocation, target load, resolver name argument, and publication.
CRT_ERROR_DIALOG_CALLS = {
    0x406746: (0x40673D, 0x406723, 0x406731),
    0x406758: (0x40674E, 0x40672B, 0x406738),
    0x406769: (None, 0x406712, 0x40671C),
}
# Each reviewed iterator records its callback argument and the loads that carry it
# to a two-argument call. Stack depths exclude the caller's return address.
VISITOR_ARGUMENT_DISPATCHES = {
    0x410640: (0x410670, "7625828d3b32975c1c22834299f065ae62434a661f6ff1686de626916f02989b", 0, (
        (0x410661, 0x41064A, 4, "serializable_wall"),
    )),
    0x410670: (0x4106A0, "d8d447ecdc2a3a0126b5fea9b7604a212494f872c859453289df6d4f486224cb", 0, (
        (0x410691, 0x41067A, 4, "broken_wall"),
    )),
    0x4E5F00: (0x4E5F3A, "ede3d8c4d43bf74e29a32fa968cda077c5c35ac38a0fb7c50b8478dc4b6e07ee", 0, (
        (0x4E5F27, 0x4E5F0C, 8, "deleted_object"),
    )),
    0x502670: (0x50277E, "4a08c1e8ea6134f4f6f7851b8486c43c4c04605c996da7dd8bf8e4026ed79e1a", 2, (
        (0x5026CC, 0x5026B7, 16, "script_group_object"),
        (0x50270C, 0x5026F7, 16, "script_group_waypoint"),
        (0x502740, 0x502691, 16, "script_group_wall"),
    )),
    0x517B70: (0x517C08, "84c4b4afb780f3da406f03b174cc0f5f17710554e7033385b9920f4df5513afb", 1, (
        (0x517BF5, 0x517B74, 12, "object_in_cell"),
    )),
    0x517C10: (0x517DB4, "5f42341fdb696972136b0ced52e4c5ffd74f40ce6c287a3a48750a9998fbb270", 1, (
        (0x517D63, 0x517C22, 20, "object_in_rectangle"),
    )),
    0x517DC0: (0x517EC3, "a1c86e370c9cf03c21b6568c8d4bd13ee6339275c940099cbfa2db113012594d", 1, (
        (0x517E8D, 0x517DC5, 24, "missile_in_rectangle"),
    )),
    0x517F00: (0x517F87, "a83e4165f39c20cc820f392c5e5fa60bf8db27812edda53b5a7e59c913c68306", 1, (
        (0x517F6A, 0x517F12, 12, "secret_wall_in_rectangle"),
    )),
    0x518170: (0x5182CF, "2c68bc41fd554cfbaacedb897604f4bb790a6c47d8509be4d94c39d8257da0d8", 2, (
        (0x518299, 0x518175, 24, "missile_in_circle"),
    )),
    0x5182D0: (0x518437, "938b36ef60cfef3be66c19d2f0ec7facae14b8ff86cc7883be5be4291714842e", 2, (
        (0x5183FA, 0x5182D5, 24, "active_waypoint_in_circle"),
    )),
}
# The circle wrappers put the caller's visitor in the local rectangle callback
# context. Each filter takes that context as its second argument.
VISITOR_CONTEXT_DISPATCHES = {
    0x518032: (
        "object_inside_circle",
        (0x518000, 0x518039, "19862e6e0a63af8e7be61b1d5d6140552d6b178c9ebffa8eb442bb7b5ff7af8f"),
        (0x517F90, 0x517FF9, "a009d1d0eeabc60140bc9638be9b28135de9b9ab2324b1c471f6918f70552798"),
        0x517F9F, 0x517FAB, 0x517FE6, 0x518000, 8,
    ),
    0x518159: (
        "object_intersecting_attack_circle",
        (0x5180B0, 0x518165, "a0d7a262119c6f7914ce1c0df40904b652de67d5d1b59ce9fbb19449478737ae"),
        (0x518040, 0x5180AC, "c9387db9841d77f239f0a4b9a73b93c191f23304982eb3c2f6545b3d7357fc88"),
        0x518051, 0x518059, 0x518079, 0x5180C1, 24,
    ),
}
VISITOR_RECTANGLE_FORWARD_WINDOW = (
    0x517ED0, 0x517EF6, "e79430669f5d75b3f0c54e725034848b6e8d6f926f3dec918ab24083e1a0d71b",
)
# For the start procedure, the final address is the state lookup call.
# For completion and continuation calls, it is the animation pointer slot.
MENU_ANIMATION_DISPATCH_PROOFS = {
    0x438359: ((0x438330, 0x438362, "70799194ae38de0c4868525765abfa4acd67a7e3fdd99ee825bc67e700274b83"), 0x34, 0x438337, 0x69B554),
    0x43C205: ((0x43C1E0, 0x43C216, "497d66b615acbc20a8abd51997460688e8be3607c01331d757ca88dd9cf38b0e"), 0x30, None, 0x43C1F7),
    0x43C245: ((0x43C220, 0x43C251, "4b65fc8ffdceaf161829eb6a1de700a683523a4bc143b6be57076c577ff60837"), 0x30, None, 0x43C237),
    0x43C2A7: ((0x43C260, 0x43C2E1, "35194493f3640f8014197a6a20021d1e1a0a6a4b9ce567a7e67c9ae8a0b3c7f4"), 0x30, None, 0x43C278),
    0x43C337: ((0x43C2F0, 0x43C371, "f4a9e3df2f5fb8e3312175a1df61ea6781c0cb6c70660f9faf4eb99b22d43767"), 0x30, None, 0x43C308),
    0x43C442: ((0x43C380, 0x43C4F1, "654555470939335bed8a974cdf4dfe666aa822433fad3b93d8fef9f4817166ab"), 0x3C, 0x43C438, 0x69B600),
    0x43C4DE: ((0x43C380, 0x43C4F1, "654555470939335bed8a974cdf4dfe666aa822433fad3b93d8fef9f4817166ab"), 0x38, 0x43C4D4, 0x69B600),
    0x447BE7: ((0x447BD0, 0x447BF0, "0b660f938f1dddbc9782aaadbabe4f9b83af63ae28a083d5db0ea259677e83d7"), 0x34, 0x447BD7, 0x69EDE4),
    0x44AAA8: ((0x44AA70, 0x44AAB1, "af2560b40285dcaeae6c3cfaf1b2450dc01122ea37e499a2699f8eb648f8806f"), 0x34, 0x44AA77, 0x69F0B8),
    0x4A1DA9: ((0x4A1D80, 0x4A1DB2, "5db76a807a5a4b7ede44fe292e644a818203e07d8275d73ea045bf644b8998e3"), 0x34, 0x4A1D87, 0x713840),
    0x4A49BD: ((0x4A49A0, 0x4A49C6, "c29554e4ee1e8fb53b6cf2e0b93c7fb09f61574beca394e500bc8f61646c1d24"), 0x34, 0x4A49A7, 0x7139E8),
    0x4A50F1: ((0x4A50D0, 0x4A514C, "836a31782167bbf0bdafb3d0b25c011523ecae47556c2704f462a704ad023d86"), 0x34, 0x4A50D7, 0x7139F8),
    0x4A6D0F: ((0x4A6C90, 0x4A6D18, "7586a9513420b47b83325bf00ad13de80f7b88c12573961c7a5ab242439ec183"), 0x34, 0x4A6C97, 0x713B50),
    0x4AA4B9: ((0x4AA490, 0x4AA4C2, "96cab249623c771d7f6a0ed7282c11b8a35875e211b2119d4fbb45bb94457fd7"), 0x34, 0x4AA497, 0x7141A0),
    0x4AAA59: ((0x4AAA10, 0x4AAA62, "7afcf38e5e9fb7e15975b1ce820bc094c5d2e00e8db56debf20d54f5b0dc14d0"), 0x34, 0x4AAA17, 0x7141C0),
    0x4AB0DD: ((0x4AB0C0, 0x4AB0E6, "37e8661ac04c4927f69f37ea6ad4af74e9ae2d928ae33a16137b9c7b9e298190"), 0x34, 0x4AB0C7, 0x7141C0),
    0x4CBBD9: ((0x4CBBB0, 0x4CBBE2, "436cf427ea73ae7437dcc77006c5581deb1dbecaa4e87c76ad6ff8db039ca559"), 0x34, 0x4CBBB7, 0x748144),
}
# These dialogs keep the supplied confirmation and cancellation procedures
# in shared slots. The original branches load the slot at response time.
MODAL_RESPONSE_WINDOW = (0x449CA0, 0x449DD1, "34d8ec24b6893ada3765a284baec97df3f11e3e3b9ac6609210102a987b1c439")
DIALOG_CALLBACK_DISPATCHES = {
    0x449A29: ("cancel_replaced_modal", 0x69F09C, 0x449A20,
               (0x449A10, 0x449BDE, "fe129c27a66efd3ba58be992ebe1c676e53c668a2fd599566761947c954fa138")),
    0x449D15: ("confirm_modal", 0x69F0A0, 0x449D09, MODAL_RESPONSE_WINDOW),
    0x449D67: ("cancel_modal", 0x69F09C, 0x449D5B, MODAL_RESPONSE_WINDOW),
    0x4BFED6: ("cancel_item_amount", 0x716650, 0x4BFEAA,
               (0x4BFE40, 0x4BFEF0, "8f0d2aff77c8214cd879225a63660cfdefc1f0f220be337a0099369de1c8ebbf")),
    0x4C02A2: ("confirm_item_amount", 0x71668C, 0x4C0275,
               (0x4C01C0, 0x4C03C5, "d383ce700c68a4a6ea2191b14293943d9a69c9ce14a3a77cf7e9fcb7f995d164")),
}
WINDOW_DISPLAY_AND_CREATION_DISPATCHES = {
    0x46BD07: ("window_tooltip", 0x180, 0x46BCF3,
               (0x46BCD3, 0x46BD31, "608cd7776d69858c00520d2b63e7bd37781e568afae80efafa43bad5696c98fd")),
    0x46C395: ("window_draw", 0x17C, 0x46C386,
               (0x46C370, 0x46C3D9, "3b607e814c43a715181528f88cfb1128e34260a9fc49128efde47008b446aa34")),
    0x4A14E0: ("notify_parent_of_new_child", 0x178, None,
               (0x4A1440, 0x4A14EF, "9a586fc07f4840c7c95a3b88cb99c05835ecfc76e97fc3f31e1c026592228f65")),
}
ITEM_AMOUNT_PREVIEW_DRAW_WINDOW = (
    0x4C0030, 0x4C01BA, "75eec8f9a1603c8c8fb67ec564a80bad018ab3fc97caa4781590d1d83f812cac",
)
WINDOW_PROPERTY_PARSER_TABLE = (0x5AFBB8, 0x5AFC50, "826478a0757a09c80f80d606752dd7661c1d1fdde5f9d31a7adb895e1e10486b")
WINDOW_PROPERTY_DISPATCH_WINDOWS = (
    (0x4A0D80, 0x4A109E, "90589ac066464bb871bc1782e3f04a1be02363a77ab9265f1a9cd938c10ad491"),
    WINDOW_PROPERTY_PARSER_TABLE,
)
SCRIPT_GROUP_LOOKUP_WINDOW = (
    0x57C0A0, 0x57C0BC, "8076e9acd5309515b49b292faea45702300146dffba932d5ec4f8704b417b206",
)
# The original startup reaches these PUSH EBP instructions with EBP zero on
# every incoming edge. Other paths in the same routine use EBP for argv.
GAME_LOOP_STARTUP_WINDOW = (
    0x401070, 0x401B06, "c80c3f3611197b16f2efdeb7c3146a04211e7cad23a3a1c35e73dc7999755178",
)
GAME_LOOP_STARTUP_ZERO_PUSHES = {
    0x401135: 0x401134, 0x40113B: 0x40113A, 0x401141: 0x401140,
    0x401881: 0x401880, 0x4018FF: 0x4018FE,
}
REVIEWED_ABSOLUTE_WRITE_SPANS = (
    (PLATFORM_CLOCK_SLOT, 4), (ADVANCED_SERVER_TAB_SLOT, 4),
    (ADVANCED_SERVER_REFRESH_TABLE, 4 * len(ADVANCED_SERVER_REFRESH_TARGETS)),
    (VQA_PLAYBACK_OPTIONS, 4), (VQA_MOVIE_FRAME_CACHE_MODE, 4),
    (VQA_DEFAULT_SETTINGS, VQA_DEFAULT_SETTINGS_SIZE),
    *((slot, 4) for slot in VQA_DIRECTDRAW_ERROR_CALLBACKS),
    *((slot, 4) for slot in VQA_MOVIE_AUDIO_DESCRIPTOR_SLOTS),
    *((slot, 4) for slot in REVIEWED_RENDERER_WRITE_SLOTS),
)
GAME_TAIL_PROOF_WINDOWS = {
    PLATFORM_CLOCK_TAIL: (
        (0x416B20, 0x416B78, "76b51d1990f6aa0c13c5f82d381f6407cb329028cf4e795c8c5e0fe257a5152b"),
    ),
    ADVANCED_SERVER_REFRESH_TAIL: (
        (0x4BDC10, 0x4BDFCF, "1865dc01f260365320d2cfd532ee9c80c40143a31f0966356c01373d6763377f"),
    ),
}
# Each index is zero-based in the original stack arguments.
CRT_COMPARISON_ARGUMENTS = {
    0x56624F: 3,  # Sort fixed-width records
    0x56641D: 4,  # Binary search of fixed-width records
}
FUNCTION_POINTER_ARGUMENTS = {
    0x40F0F0: ("world_update_packet_callbacks", 1),
    0x410640: ("map_wall_callbacks", 0),
    0x410670: ("map_wall_callbacks", 0),
    0x426600: ("hash_table_visitor_callbacks", 1),
    0x42EBB0: ("focus_callbacks", 1),
    **{setter: (source, 0) for setter, (source, _, _) in GAME_LOOP_CALLBACKS.items()},
    0x44DAB0: ("screen_fade_callbacks", 2),
    0x44DB30: ("screen_fade_callbacks", 2),
    0x46C3E0: ("window_constructor_callbacks", 6),
    0x46D750: ("screenshot_capture_callbacks", 8),
    0x47D5B0: ("render_source_callbacks", 0),
    0x48A210: ("display_mode_callbacks", 0),
    0x49AB00: ("drawable_rectangle_callbacks", 1),
    0x4AF690: ("particle_sample_callbacks", 1),
    0x4AFB60: ("particle_update_callbacks", 1),
    0x4AFB70: ("particle_draw_callbacks", 1),
    0x4AFCF0: ("particle_emitter_callbacks", 0),
    MOVIE_COMPLETION_SETTER: ("movie_completion_callbacks", 0),
    0x4BEDE0: ("plasma_segment_callbacks", 6),
    0x4E5F00: ("deleted_object_visitor_callbacks", 0),
    0x502670: ("script_group_visitor_callbacks", 2),
    0x517B70: ("spatial_callbacks", 1),  # Single grid cell
    0x517C10: ("spatial_callbacks", 1),  # Objects in a rectangle
    0x517DC0: ("spatial_callbacks", 1),  # Missiles in a rectangle
    0x517ED0: ("spatial_callbacks", 1),  # Objects and missiles in a rectangle
    0x517F00: ("spatial_callbacks", 1),  # Secret walls in a rectangle
    0x517F90: ("spatial_callbacks", 2),  # Objects in a circle
    0x518040: ("spatial_callbacks", 2),  # Objects intersecting a circle
    0x518170: ("spatial_callbacks", 2),  # Missiles in a circle
    0x5182D0: ("spatial_callbacks", 2),  # Active waypoints in a circle
    0x555000: ("lobby_discovery_callbacks", 0),
    **{routine: ("comparison_callbacks", index) for routine, index in CRT_COMPARISON_ARGUMENTS.items()},
    0x567701: ("crt_atexit_callbacks", 0),
    0x56777F: ("crt_atexit_callbacks", 0),
    0x567C56: ("crt_thread_callbacks", 0),
    0x56E104: ("directdraw_device_callbacks", 0),  # DirectDrawEnumerateA
}
# The IDirectDrawSurface::EnumAttachedSurfaces callback is passed after
# the interface pointer and context at these two original call sites.
DIRECTDRAW_ATTACHED_SURFACE_ENUM_SITES = {
    0x48AE34: 0x48AD40,
    0x48AEBA: 0x48AE80,
}
CRT_BEGIN_THREAD = 0x567C56
CRT_CREATE_THREAD_SITE = 0x567C8E
CREATE_THREAD_SLOT = 0x5811D8
CRT_INSTALL_UNHANDLED_FILTER = 0x56C356
CRT_SET_UNHANDLED_FILTER_SITE = 0x56C35B
SET_UNHANDLED_EXCEPTION_FILTER_SLOT = 0x5811EC
WIN32_CALLBACK_ARGUMENTS = {
    (CRT_BEGIN_THREAD, CRT_CREATE_THREAD_SITE): (CREATE_THREAD_SLOT, "win32_thread_start_callbacks", 2),
    (CRT_INSTALL_UNHANDLED_FILTER, CRT_SET_UNHANDLED_FILTER_SITE):
        (SET_UNHANDLED_EXCEPTION_FILTER_SLOT, "win32_unhandled_exception_filters", 0),
}
# Original call setups where an argument survives calls, string
# stores or other operations the general argument walk cannot follow.
# Each key identifies the routine, call site and zero-based argument. After
# the digest, a window can list its reviewed internal (source, target) edges.
REVIEWED_CALLBACK_ARGUMENT_WINDOWS = {
    # F4 saves both response pointers before looking up the dialog text.
    (0x42D6B0, 0x42E342, 4): (0x42E303, 0x42E308, "d9aec12e7c4fb9b956bf0ab2527df6d0a53bc6457142632adf31eb43fea6b559"),
    (0x42D6B0, 0x42E342, 5): (0x42E303, 0x42E303, "d9aec12e7c4fb9b956bf0ab2527df6d0a53bc6457142632adf31eb43fea6b559"),
    # The autosave confirmation prepares two localized strings after the callbacks.
    (0x445840, 0x445A5A, 4): (0x445A19, 0x445A1E, "4c1c78d2ac68d4ddf6a19a3f71519022220b7e7289406493f77d89af85b2ae01"),
    (0x445840, 0x445A5A, 5): (0x445A19, 0x445A19, "4c1c78d2ac68d4ddf6a19a3f71519022220b7e7289406493f77d89af85b2ae01"),
    # The campaign save window sets its flags after pushing the input callback.
    (0x46C730, 0x46C761, 1): (0x46C753, 0x46C753, "93ca67ea9a779d60009669ccda502233c312fd5a823db8ee299d54afa3635860"),
    # The manual load dialog resolves localized strings after both response callbacks.
    (0x46C920, 0x46CA66, 4): (0x46CA25, 0x46CA2A, "4eb28543f3170ea99bfac9abfb9cf78255a55ec22766efeba5b8c084afbf039d"),
    (0x46C920, 0x46CA66, 5): (0x46CA25, 0x46CA25, "4eb28543f3170ea99bfac9abfb9cf78255a55ec22766efeba5b8c084afbf039d"),
    # The overwrite dialog resolves localized strings after both response callbacks.
    (0x46C920, 0x46CB5E, 4): (0x46CB17, 0x46CB1C, "397e792f0dfca2a39fe062da679434500e3255e90e0169c4a58c0fd2dfc99d70"),
    (0x46C920, 0x46CB5E, 5): (0x46CB17, 0x46CB17, "397e792f0dfca2a39fe062da679434500e3255e90e0169c4a58c0fd2dfc99d70"),
    # The caller pushes each wall callback before calculating its x87 bounds.
    (0x518EE0, 0x51918B, 1): (0x5190FF, 0x5190FF, "e9dd40dea2f92fb90146b7f2c1334fbeea00218f647f41483c595e97a3d66d7c"),
    (0x51B100, 0x51B7C7, 1): (0x51B758, 0x51B758, "36f1dd799df8cdd84c8a1e53b1ef838382b268545b93f772667db2d4aefc2597"),
    (0x484E60, 0x484F80, 1): (0x484F2F, 0x484F43, "eb45d2ed7dffdef3ab2b56b662cf8b3e60a29dbb6bd244fd86015003b516b348"),
    (0x44E320, 0x44E388, 2): (0x44E37B, 0x44E37B, "63aaa05d485e41dbc9276bc535b381053767a1e288cf996307424740abe1c513"),
    (0x44E630, 0x44E6AB, 2): (0x44E694, 0x44E694, "c2c3de364969418e057d34b83dac941010345a514b6c7bbd171d9f00406fc6d6"),
    (0x44E6F0, 0x44E84F, 2): (0x44E839, 0x44E839, "8e8fe0ff510b39206611d0eed3a81679bc158b2db5c7cf5be6b0b59fd085e279"),
    (0x450160, 0x45053C, 2): (0x45051E, 0x45051E, "9fc121a5d3f918754b4886fa669479c41d837fbd60503dd76d57de01962f84e2"),
    # Target search stores the caster in the callback context before the scan.
    (0x4E6EA0, 0x4E6ED7, 2): (0x4E6EBF, 0x4E6EC0, "02955ed64c77bcf8632c830e18b0909580ed2078026a4625d6b619eab26a19f6"),
    # The radius lookup leaves the callback in place for the circle scan.
    (0x52BEB0, 0x52BED0, 2): (0x52BEB5, 0x52BEB6, "196e8d28118c8b0f61ec65e0e7caefa86a83ae3ddfeca435d748f68685aab44b"),
    (0x52D060, 0x52D0F7, 1): (0x52D069, 0x52D069, "0d5305e89d211578c91b95a5caf7f3888c543e7f6506d3d64c273354b5543ed7"),
    (0x52DE40, 0x52DE68, 2): (0x52DE4C, 0x52DE4C, "11cf92d28613b86fe81c682ece70cba2dc4f73ffa776fc707d22b0067846ea52"),
    (0x52E610, 0x52E651, 2): (0x52E62D, 0x52E630, "3abf0629b5fe7eca7d1155e65f4e3662c2232337a1f1456720ae4de9f868500f"),
    # Death Ball pushes the missile visitor before loading the cancel radius.
    (0x53D080, 0x53D0D2, 2): (0x53D0B2, 0x53D0B2, "42926d4ac960964044cd853c022cfc59b5191d58c3c2eb7b2d445a3156c50706"),
    (0x4505B0, 0x4505CC, 2): (0x4505B5, 0x4505B5, "0910415cd22f366b90c6c18507dd52f3043de01e03e17dd0ab19a64e74aa860b"),
    (0x44E560, 0x44E59C, 6): (0x44E56D, 0x44E56D, "10d00daf745de635a7842740a262b5afa7eacd518a54da12a9d3c3dc20f6a22f"),
    (0x45ADF0, 0x45AFF6, 3): (0x45AFDC, 0x45AFDC, "ef3df65b63f37960f5ed345133a46d88f43e1dc98b90534435cad6b9612fa860"),
    (0x45D570, 0x45D6D5, 6): (0x45D67B, 0x45D67B, "68eb5bd9d918b35f6fb8e0f3ad5b25f1c419d05eb3045e676b1f47868f8e4dbe"),
    (0x445840, 0x4459DE, 4): (0x445997, 0x44599C, "811d36d1f14d0a335064ea90e973f879218e16235d6109b09685bdfc3a6ea864"),
    (0x445840, 0x4459DE, 5): (0x445997, 0x445997, "811d36d1f14d0a335064ea90e973f879218e16235d6109b09685bdfc3a6ea864"),
    (0x4A18E0, 0x4A1984, 4): (0x4A1947, 0x4A1949, "c27ec35e76b6885a0a6888cf1ffd3b08df3891fa3bb783b0566a5da087739496"),
    (0x4A1AA0, 0x4A1B76, 4): (0x4A1B32, 0x4A1B34, "dc22df7ea14c4bc955c69a01ac6c8abefa32378f6f155d82b6f64a0260b7053c"),
    # Both confirmation branches pass the same callback. The autosave notice
    # reaches the same dialog call with a null confirmation argument.
    (0x4A5710, 0x4A5938, 4): (0x4A57F2, 0x4A58CC, "4249353c31e454757b08a344e335ff93213b25f0189114e9368d55dce384faa7",
                              (0x4A5838, 0x4A5894), (0x4A584D, 0x4A5894), (0x4A588F, 0x4A592D),
                              (0x4A58D3, 0x4A5902), (0x4A5900, 0x4A592D)),
    (0x5408D0, 0x540952, 2): (0x540930, 0x540930, "f6b9615b9ce39732851bab38ad6980d1363b482a6ebf4b6896bada7657203a22"),
    # _beginthread fills the allocated thread record around the CreateThread
    # arguments. The third argument is the CRT wrapper that invokes the saved user routine.
    (CRT_BEGIN_THREAD, CRT_CREATE_THREAD_SITE, 2): (0x567C76, 0x567C7A, "28f5c06b6d17b1f1b743346e77e70025d932daebd463ef0b537b26f15049a065"),
    # Decoder creation can branch to the configured allocator after pushing
    # the selector. The other sites update decoder or chunk fields before calling it.
    (0x55A7B0, 0x55A832, 1): (0x55A808, 0x55A808, "328ddef51fd5f94d12e020d1843cca7960edbc4314baef75271e70604447ce50",
                              (0x55A80E, 0x55A832)),
    (0x55A7B0, 0x55AD00, 1): (0x55ACF7, 0x55ACF7, "1bca99386dcf8c85bf7dc9dea68b9634fbf37172af23578be3ff0169e9f99ac9"),
    (0x55EAC0, 0x55EB24, 1): (0x55EB17, 0x55EB17, "61992078af9b4796898a6286e6a43a0dc137f494fcd940b6faade979c7acf449"),
    (0x55EAC0, 0x55EB66, 1): (0x55EB60, 0x55EB60, "35635178f32c41a0238c065ca33e2ebe04530dd11f6e1acfdb38c6a173ec1aa5"),
    (0x55ECE0, 0x55ED30, 1): (0x55ED23, 0x55ED23, "99a30b5eae0f3406b633b4394c6606a0507871b23319a0b34dfa5b293d8f5be4"),
    (0x561980, 0x561AC8, 1): (0x561ABF, 0x561ABF, "3efd5367124f124480194ca5e302a84cfe9dac298d0641fd9d50a017a372f9f8"),
    (0x561980, 0x561C5F, 1): (0x561C50, 0x561C50, "5ad60c7c6a8b819e15e7ec3bb677c1c43786968a6d89b3a6c23dc194ca76a46b"),
    (0x561980, 0x561EFA, 1): (0x561EF1, 0x561EF1, "b1101181441985ac35202ddf42f988c4ca602f9f37c569caafab4e6ea610fcc8"),
    (0x561980, 0x561FEC, 1): (0x561FE3, 0x561FE3, "8c65d2232ba7690b97abdb7e66434e2470398f5dcfd4b0ca6367cd7532473d63"),
}
# A saved wall spell is associated with its three duration callbacks.
SAVED_WALL_CALLBACK_STORES = {
    0x5003B0: (0x5003FD, 0x500412, "3898c20a5da3c33b9f7865c8ac662ba1e3f97dd8ae783a9c76b57eeb89c57310",
               ((0x5003FD, 0x5C), (0x500404, 0x60), (0x50040B, 0x64))),
}
# The exact original sector and disc bodies keep their selected raster
# callback in a callee-saved register across calls to the span routines.
RASTER_CALLBACK_ROUTINES = {
    0x4AE6F0: (0x4AEBCA, "edi", "61c42bfa0ad5c5a24ef9eccb987d78a94fab4e96bc69dd9cf602eaf25f7cd3fa"),
    0x4B0BC0: (0x4B0D29, "esi", "ed99acec3fd2dd2c1d3b880bbe9a061ec6fdd24f5ff7ff7d7df23a3ddf0eddc4"),
}
RASTER_SPAN_SLOTS = {0x973C48, 0x973C54}
# Reviewed bodies that store alternative callbacks in a stack local or a
# register. Verify the body digest and operands before reporting the targets.
REVIEWED_CALLBACK_CHOICES = {
    # Video pixel mode chooses the indexed or packed floor stamp in EBX.
    0x4745F0: ("floor_draw_register", 0x4746C0, "ca4c14a018c842f75cf63d32e1b6b43b9d782943efcef8f0b4340b10ae7b30d1",
               ((0x4745F9, "ebx"), (0x474600, "ebx")), ((0x474644, "ebx", (0x4745F9, 0x474600)),)),
    # The packed stamp selects either a word copy or RGB565 conversion.
    0x476AE0: ("floor_copy_stack", 0x476D61, "eee56d3b07d566ba95e8f5639acdbccfc16e9f4ffcd383aecb346401e2a141d0",
               ((0x476B4D, 0x34), (0x476B59, 0x34)),
               ((0x476CCE, 0x40, (0x476B4D, 0x476B59)), (0x476CDD, 0x4C, (0x476B4D, 0x476B59)),
                (0x476CF1, 0x40, (0x476B4D, 0x476B59)))),
    0x480EF0: ("raster_stack", 0x481404, "0e0e8543c256cbbd6d2d9ff59e1342059cdad4b8540fb7f2b4b9bb5091222ae3",
               ((0x480F30, 0x18), (0x480F3C, 0x18)),
               ((0x481297, 0x2C, (0x480F30, 0x480F3C)), (0x481356, 0x2C, (0x480F30, 0x480F3C)))),
    # The important sender uses the ordinary writer for the local host slot
    # and the writer that accounts for packed world bytes for remote slots.
    # The short header path checks the slot again and only runs for clients.
    0x4E5770: ("important_send_stack", 0x4E5A83, "b6a01ee3f095e4fe51947b9bd8801c1ad20fca798fc140b05994e6b3a97c2d32",
               ((0x4E57AF, 0x14), (0x4E57B9, 0x14)),
               ((0x4E58EB, 0x24, (0x4E57B9,)), (0x4E5922, 0x24, (0x4E57AF, 0x4E57B9)),
                (0x4E59A9, 0x24, (0x4E57AF, 0x4E57B9)), (0x4E59C8, 0x24, (0x4E57AF, 0x4E57B9)))),
}
RENDER_SPAN_CALLBACK_STORES = {
    0x430D0A: 0x9756C0,
    0x430D14: 0x9756C8,
    0x430D29: 0x9756C0,
    0x430D33: 0x9756C8,
    0x430E8C: 0x9756C0,
    0x430E96: 0x9756C8,
    0x430EAB: 0x9756C0,
    0x430EB5: 0x9756C8,
}
# SelectRectangleDrawingOperations_49CB50 installs the packed, MMX, and
# indexed implementations. Some stores share a callback loaded into EAX.
RECTANGLE_CALLBACK_STORES = {
    0x49CB6A: 0x7131FC,
    0x49CB7D: 0x7131F0, 0x49CB87: 0x713204, 0x49CB8C: 0x71320C,
    0x49CB91: 0x7131F8, 0x49CB9B: 0x713208, 0x49CBA5: 0x7131F4, 0x49CBAF: 0x713200,
    0x49CBC4: 0x7131F0, 0x49CBCE: 0x713204, 0x49CBD3: 0x71320C,
    0x49CBD8: 0x7131F8, 0x49CBE2: 0x713208, 0x49CBEC: 0x7131F4, 0x49CBF6: 0x713200,
    0x49CC06: 0x7131FC, 0x49CC10: 0x713204, 0x49CC1A: 0x71320C,
    0x49CC24: 0x7131F8, 0x49CC2E: 0x713208, 0x49CC38: 0x7131F4, 0x49CC42: 0x713200,
}
# InitializeCursorRenderResources_48B1F0 selects the indexed or packed cursor
# renderer and its opaque and tinted runs, then chooses a cursor surface blit.
CURSOR_RENDER_CALLBACK_STORES = {
    0x48B2B4: 0x6F7C10, 0x48B2BE: 0x6F7C40, 0x48B2C8: 0x6F7C34,
    0x48B2D9: 0x6F7C10, 0x48B2E3: 0x6F7C40, 0x48B2E8: 0x6F7C34,
    0x48B2F2: 0x6F7BF0, 0x48B300: 0x6F7BF0,
}
# These original sprite and Glyph routines install object update handlers.
# Do not treat arbitrary stores to the same offset in another object as callbacks.
REVIEWED_UPDATE_CALLBACK_STORES = {
    0x48F1E2: (0x1CC, "eax", "secondary_drawable_update_callbacks"),
    0x4995E4: (0x1D0, "esi", "primary_drawable_update_callbacks"),
    0x49991C: (0x1CC, "esi", "secondary_drawable_update_callbacks"),
    0x4CE300: (0x1CC, "esi", "secondary_drawable_update_callbacks"),
    0x4FAB49: (0x2E8, "esi", "server_object_update_callbacks"),
    0x52D839: (0x2E8, "esi", "server_object_update_callbacks"),
    0x537E41: (0x2E8, "esi", "server_object_update_callbacks"),
}
# The two modes select separate pack, unpack, and span copy handlers.
PIXEL_CONVERSION_CALLBACK_STORES = {
    0x47FF05: 0x975D3C,
    0x47FF0F: 0x975398,
    0x47FFE7: 0x975D4C,
    0x480001: 0x975D3C,
    0x48000B: 0x975398,
    0x4800D3: 0x975D4C,
}
# Constant installations in the original mode selectors. The RGB packer
# temporarily installed at 00434CD1 is restored from a saved value at
# 00434D87, so the restore does not introduce another target.
REVIEWED_RENDERER_SLOT_STORES = {
    BITMAP_GLYPH_DRAW_SLOT: {0x43F1D2: 0x43FE90, 0x43F1DE: 0x440360},
    **REVIEWED_RECTANGLE_SLOT_STORES,
    # The floor slots initially select the textured tile and edge routines.
    0x5ACD3C: {0x481429: 0x4815E0, 0x481448: 0x481770},
    0x5ACD40: {0x481433: 0x481900, 0x481452: 0x481BE0},
    # DirectDraw blit and software back-buffer copy modes.
    0x714204: {0x4AD109: 0x4AD180, 0x4AD155: 0x4AD2A0, 0x4AD163: 0x4AD1E0},
    # Fullscreen rotation, fullscreen flip, or windowed copy.
    0x6F7BA0: {0x48A1AB: 0x48AB50, 0x48A1BB: 0x48AAF0, 0x48A48A: 0x48ABC0},
    # Scaled or unscaled cursor blit and indexed or packed cursor draw.
    0x6F7BF0: {0x48B2F2: 0x48BA50, 0x48B300: 0x48B840},
    0x6F7C10: {0x48B2B4: 0x48C200, 0x48B2D9: 0x48C320},
    0x6F7C34: {0x48B2C8: 0x48C4D0, 0x48B2E8: 0x48C420},
    0x6F7C40: {0x48B2BE: 0x48C480, 0x48B2E3: 0x48C420},
    # The active image mode selects the circle blend and plain routines.
    0x714C64: {0x4B0B47: 0x4B2480, 0x4B0B61: 0x4B1A60},
    0x714C68: {0x4B0B3D: 0x4B1380, 0x4B0B57: 0x4B0D30},
    # Palette and pixel packing modes.
    0x69A014: {0x4338EA: 0x435200, 0x433914: 0x4351C0, 0x43392A: 0x435180, 0x434CD1: 0x4351C0},
    0x975240: {0x4338F4: 0x435280, 0x43391E: 0x435280, 0x433934: 0x435240},
    0x975380: {0x4338FE: 0x434EC0, 0x43393E: 0x434E80},
    # Indexed and packed line rasterizers.
    0x973C40: {0x49E438: 0x49F010, 0x49E45C: 0x49EFC0},
    0x973C44: {0x49E442: 0x49ED80, 0x49E466: 0x49ED80},
    0x973C48: {0x49E413: 0x49F210, 0x49E41F: 0x49F180, 0x49E47A: 0x49F0F0},
    0x973C4C: {0x49E424: 0x49F420, 0x49E484: 0x49F3A0},
    0x973C50: {0x49E42E: 0x49E930, 0x49E452: 0x49E540},
    0x973C54: {0x49E40E: 0x49F180, 0x49E470: 0x49F060},
    # Palette- and format-specific sprite run writers.
    0x973F1C: {
        0x4C5F7C: 0x4C7060, 0x4C5FAD: 0x4C6FD0, 0x4C5FC5: 0x4C6E40,
        0x4C6013: 0x4C6FD0, 0x4C602B: 0x4C6E40, 0x4C6068: 0x4C7060, 0x4C6091: 0x4C6DE0,
        0x4C7508: 0x4C91C0, 0x4C7538: 0x4C94D0, 0x4C7560: 0x4C92F0, 0x4C75A0: 0x4C9050,
        0x4C75C8: 0x4C8EC0, 0x4C7601: 0x4C91C0, 0x4C763A: 0x4C8DF0,
        0x4C772E: 0x4C91C0, 0x4C7754: 0x4C94D0, 0x4C7772: 0x4C92F0, 0x4C779F: 0x4C9050,
        0x4C77BA: 0x4C8EC0, 0x4C77E6: 0x4C91C0, 0x4C7812: 0x4C8DF0,
    },
    0x973F54: {0x4C5F28: 0x4C6E40, 0x4C74B0: 0x47D640, 0x4C76E5: 0x47D640},
    SPRITE_PIXEL_READER_SLOT: {0x47D293: 0x42FB30},
    0x973F60: {0x47D217: 0x4C7670, 0x47D223: 0x4C7440, 0x47D22F: 0x4C5EB0},
    0x973F84: {
        0x4C5EE1: 0x4C69A0, 0x4C5F00: 0x4C73A0, 0x4C5F72: 0x4C6BA0, 0x4C5FA3: 0x4C6BF0,
        0x4C5FCF: 0x4C6C60, 0x4C6009: 0x4C6B50, 0x4C6035: 0x4C6A00, 0x4C605E: 0x4C6BA0,
        0x4C6087: 0x4C69A0, 0x4C7470: 0x4C80E0, 0x4C748E: 0x4C9B20, 0x4C74FE: 0x4C86B0,
        0x4C752E: 0x4C8A30, 0x4C7556: 0x4C8850, 0x4C7596: 0x4C8410, 0x4C75BE: 0x4C8130,
        0x4C75F7: 0x4C86B0, 0x4C7617: 0x4C8D60, 0x4C7625: 0x4C80E0, 0x4C76A3: 0x4C80E0,
        0x4C76C1: 0x4C9B20, 0x4C7724: 0x4C8760, 0x4C774A: 0x4C8C00, 0x4C7768: 0x4C8850,
        0x4C7795: 0x4C8570, 0x4C77B0: 0x4C82C0, 0x4C77DC: 0x4C8760, 0x4C77FA: 0x4C8D60,
        0x4C7808: 0x4C80E0,
    },
    0x973F8C: {
        0x4C5F1E: 0x4C7110, 0x4C5F39: 0x4C7240, 0x4C74A6: 0x4C96A0, 0x4C74C5: 0x4C97F0,
        0x4C75ED: 0x4C9970, 0x4C76DB: 0x4C96A0, 0x4C76FA: 0x4C97F0, 0x4C77D2: 0x4C9970,
    },
    # Span drawing and packed pixel conversion.
    0x9756C0: {
        0x430D0A: 0x480950, 0x430D29: 0x480BE0, 0x430D62: 0x485880,
        0x430E8C: 0x480BE0, 0x430EAB: 0x480950,
    },
    0x9756C8: {0x430D14: 0x4805A0, 0x430D33: 0x480860, 0x430E96: 0x480860, 0x430EB5: 0x4805A0},
    0x975398: {0x47FF0F: 0x480220, 0x48000B: 0x4801B0},
    # Wall rasterization, world lights and tile-light ramp expansion.
    0x975D2C: {0x430CE8: 0x480EF0, 0x430D99: 0x484B70},
    0x975D30: {0x430CD4: 0x468F80, 0x430D85: 0x484E60},
    0x975D3C: {0x47FF05: 0x480250, 0x480001: 0x4801E0},
    0x975D40: {0x430CCA: 0x4814F0, 0x430D7B: 0x481470},
    0x975D48: {0x430CDE: 0x469920, 0x430D8F: 0x485740},
    0x975D4C: {0x47FFE7: 0x480EB0, 0x4800D3: 0x4052E0},
}
RENDERER_INITIAL_TARGETS = {0x5ACD3C: 0x4815E0, 0x5ACD40: 0x481900}
# Both arbitrary-alpha branches store EDX, which still holds the type-3
# indexed run handler installed before the shade and alpha branches.
INDEXED_SPRITE_BLEND_WINDOW = (0x4C5EB0, 0x4C60A5, "ed0af6b461d8f592f60d6f338801021c3876dd9f0313d26683ee7b349845aaef")
INDEXED_SPRITE_BLEND_STORES = {0x4C5FC5: 0x4C6E40, 0x4C602B: 0x4C6E40}
REGISTER_OPERATIONS = {"add", "and", "dec", "inc", "lea", "mov", "movsx", "movzx", "or", "sub", "xor"}
NO_STACK_WRITES = {"fadd", "fdiv", "fild", "fld", "fmul", "fsub", "fsubr", "nop"}
LOW_BYTE_REGISTERS = {"eax": "al", "ebx": "bl", "ecx": "cl", "edx": "dl"}
REGISTER_PARTS = {
    "eax": {"eax", "ax", "al", "ah"},
    "ebx": {"ebx", "bx", "bl", "bh"},
    "ecx": {"ecx", "cx", "cl", "ch"},
    "edx": {"edx", "dx", "dl", "dh"},
    "esi": {"esi", "si"},
    "edi": {"edi", "di"},
    "ebp": {"ebp", "bp"},
    "esp": {"esp", "sp"},
}
REGISTER_FAMILY = {part: full for full, parts in REGISTER_PARTS.items() for part in parts}
IAT_VOLATILE_REGISTERS = {"eax", "ecx", "edx"}
# These routines keep imports across reviewed local calls and COM methods. Verify
# the complete caller before allowing an unknown callee to preserve them.
REGISTER_IMPORT_PRESERVATION_WINDOWS = {
    # The same drive-type import is reused on the next pass after the two
    # direct calls in the optical-drive branch return with ESI preserved.
    0x423CF0: (0x423EBC, "9b6054a021b7bed2bc7d17589c436cd63a27a7cdc103500f25d4dba536468c3f",
               (0x423D47, 0x423D5F)),
    # One CoCreateInstance address serves IChat, IDownload and INetUtil.
    0x40CE60: (*WESTWOOD_SERVICE_START_WINDOW[1:], (0x40CF98, 0x40CFBB, 0x40CFE0, 0x40D002)),
    # The directory event retains CreateDirectoryA through the selected state
    # and the helpers across every iteration of the event loop.
    0x41DB90: (0x41DCAE, "a10a82e6fefd5f58861a51af76ff0f0cdb74caf887abe4504a18678e70af73f5",
               (0x41DBBA, 0x41DBC0, 0x41DBD8, 0x41DBE4, 0x41DBEE, 0x41DBF9, 0x41DC13, 0x41DC2A,
                0x41DC58, 0x41DC61, 0x41DC6D, 0x41DC75, 0x41DC7C, 0x41DC81, 0x41DC8A)),
    # The sound stream retry paths retain the same Miles import while
    # looking up the configured data path and building the fallback name.
    0x43D6C0: (0x43D8D1, "0f8ec7affcd17fc80d27902e3b69c97cf552284deb2d8eec9eb8d07f208efeaf",
               (0x43D799, 0x43D7A6, 0x43D7C8)),
    0x44D660: (0x44D7DD, "1fc6d4741f7c4dec3ecd3933402fe909391868ecd397057eaf767548f3259655",
               (0x44D70F, 0x44D731)),
    # The rule list retains FindNextFileA across name filtering and insertion.
    0x4CED40: (0x4CEECC, "8c6e5bf93f0efd931341814156a040614f8ea0e7475450314c9267dd45e81acd",
               (0x4CEE4D, 0x4CEE66, 0x4CEE87, 0x4CEEA2)),
    # The auxiliary image loader keeps SetCurrentDirectoryA across the file
    # and pixel-buffer calls used before restoring the caller's directory.
    0x47A960: (0x47AD3F, "6fb3f385eef8971ac277701fb9824ec954c7271d89f79e08ac14476a67937cd3",
               (0x47A9C9, 0x47A9E2, 0x47A9F3, 0x47AA24, 0x47AA4E, 0x47AA67, 0x47AAB0, 0x47AADA, 0x47AD1D)),
    # The CRT keeps the conversion or lock-release import across allocation,
    # locale-state updates, and the conversion itself.
    0x403D1A: (0x403E4C, "4572ca7054881ae343c5f699cd3a5d78d2df203194aec340686d6d2c52cbc04b",
               (0x403DB6,)),
    0x404FCB: (0x405028, "c5534897d36f818ab36ceccc7333346b91fcae13ee82320683a7f94f64e66252",
               (0x404FF2, 0x405004, 0x405015)),
    0x406DA0: (0x406DF9, "f1d2302c265e69f3fed6b5dbe5e53a0c444116763652fefb869358b69263dd1f",
               (0x406DC7, 0x406DD6, 0x406DE6)),
    0x408293: (0x408302, "91f618de6f073a52e69551917b77093e6da953b579dda5468806fea43d770700",
               (0x4082D2, 0x4082DF, 0x4082EF)),
    0x408489: (0x4084F7, "f936c0e296925741317e781fd64539da59342043c5d31b8b4d2cce35db79635f",
               (0x4084B5, 0x4084D9)),
    # The device description search preserves EBX and EBP on the retry path.
    0x43EAD0: (0x43EC0B, "56939d6bc66d18eb3a8eec6ecc761288a9f0577c9cf32726c7613d26119220f3",
               (0x43EB7E,)),
    # The campaign slot list retains GetDateFormatA in EBP while calling the
    # window message wrappers, string lookup, and save preview helpers.
    0x46CE40: (0x46D57D, "d812f745e0e71f5c17e75425f768aec9f20b38f500de76dfe24d7f7fccf5397e",
               (0x46CFA4, 0x46CFC4, 0x46CFDD, 0x46CFFB, 0x46D011, 0x46D02C, 0x46D042, 0x46D055,
                0x46D077, 0x46D090, 0x46D0B1, 0x46D0BF, 0x46D0E5, 0x46D0FB, 0x46D106, 0x46D11D,
                0x46D14A, 0x46D185, 0x46D1B4, 0x46D1EF, 0x46D21E, 0x46D259, 0x46D27E, 0x46D2BD,
                0x46D2E2, 0x46D321, 0x46D346, 0x46D389, 0x46D3A7, 0x46D3C5, 0x46D3D0, 0x46D3D9,
                0x46D3F3, 0x46D40B, 0x46D469, 0x46D481)),
    0x48BA50: (0x48BD88, "7db69b01aedc265d39eb2cb63a9024469a8e03aab9b513b4fd58cc92f5472e65",
               (0x48BA93, 0x48BAA2, 0x48BAF3, 0x48BB5D, 0x48BBA7, 0x48BBB6,
                0x48BC08, 0x48BC22, 0x48BC49, 0x48BC68, 0x48BCC8)),
    0x48BEB0: (0x48BF6E, "0bdc4cfcf425b1b9adeeae89bf9b82f2c7e2c624f0a43c4c8d842f6ebdc172c6",
               (0x48BF03, 0x48BF0D, 0x48BF15, 0x48BF1C, 0x48BF33, 0x48BF4A, 0x48BF56)),
    # Save enumeration keeps the Win32 iterators live over allocation, path
    # formatting, and save preview processing.
    0x4A5150: (0x4A5689, "2c55aa264fe74189a1b1e321ac35b22764625f7c0d0eb6577d02b0d8d224ea94",
               (0x4A52B8, 0x4A52FF, 0x4A5313, 0x4A531F, 0x4A5366, 0x4A537C, 0x4A538A)),
    0x4A75C0: (0x4A7A52, "02cc5d8e4899be3a8b214369bb65bd7fe06a31f177f32163e20d9e2c46128501",
               (0x4A793B, 0x4A7986, 0x4A7995, 0x4A79A2, 0x4A79B0)),
    # Native map download keeps the same directory creator across the parent
    # and archive-directory checks.
    0x4ABAD0: (0x4ABD97, "fff04734ebfd89a6ba8ea8b8ec6c5c94fd37323828f6ce49723c68a70ae398ac",
               (0x4ABCFD,)),
    0x4DC630: (0x4DC7C8, "a9f597961808230f1e4ab7ad2038b7aa4cf334eec0b20410f226dc8997bd0b00",
               (0x4DC717, 0x4DC72C, 0x4DC777, 0x4DC78C, 0x4DC7B3)),
    0x4DC7D0: (0x4DC968, "90b679a66606abe84f131c2561d84e740ed585752695f368b2168edf4e97d511",
               (0x4DC8B7, 0x4DC8CC, 0x4DC917, 0x4DC92C, 0x4DC953)),
    0x4DCD40: (0x4DCDFA, "b6169568c7140c9693b319420f5929dfca6f1694ff474469ff13ed641e804c88",
               (0x4DCDB8, 0x4DCDD2, 0x4DCDE2)),
    # The Quest transition prepares and restores each player's temporary save
    # while retaining DeleteFileA across both the restore and the player loop.
    0x4FC6D0: (0x4FC948, "70d63a081945be0f994a0debacd0fd6d5db50c014c42a5982b175c5d4318cf62",
               (0x4FC803, 0x4FC81E, 0x4FC836, 0x4FC84F, 0x4FC86F, 0x4FC892, 0x4FC898)),
    # The client retains htons while obtaining a local port and reuses bind
    # on the address-in-use retry. Discovery keeps recvfrom across the drain.
    0x554760: (0x5549E4, "5a257b0c62f1946805dd1de3fbee5b233fe7cded111ad134e3cf73b7c7d36b4d",
               (0x554898,)),
    0x554D70: (*LOBBY_DISCOVERY_RECEIVE_WINDOW[1:],
               (0x554E4F, 0x554EC5, 0x554ED9, 0x554EE3, 0x554EF0, 0x554EFE, 0x554F11,
                0x554F18, 0x554F25, 0x554F30, 0x554F55, 0x554F5F, 0x554F6A)),
    0x555430: (0x5554F9, "fb875522882ad4a2e21b5cce276b6d0f0ba84667e92f4abe73717caa93bd0c54",
               (0x5554A7, 0x5554AE, 0x5554B8, 0x5554C5, 0x5554D2, 0x5554DA)),
    0x555520: (0x5555C5, "0f89885ff397fe61826f7baaa124fe1b72730414a3bc6a4294d835df3d5a412c",
               (0x555530, 0x555541, 0x555559, 0x55556C, 0x555585, 0x555591, 0x5555A3)),
    0x567153: (0x5671C2, "cce6e8b3c9e36ed449eb43d457b7184e15eca1aabda1794cdf0bc80ee5dc9ff0",
               (0x567192, 0x56719F, 0x5671AF)),
    0x56B0A1: (0x56B115, "e04afaa4d339aa471a11bb1a143781a835297b35d3dfcf128f8c13f2c5280f0a",
               (0x56B0E4, 0x56B0F1, 0x56B101)),
    # The Telnet client loop retains inet_ntoa across input, console logging
    # and command handling. Its broadcast loop retains send across formatting.
    0x579190: (0x57934F, "c8575934136b0a040d9713ba12fbfceeafaf28bf7bed8954f7cbde9952da6910",
               (0x5791C8, 0x579202, 0x579214, 0x579228, 0x57923A, 0x57925E, 0x579278, 0x579286, 0x579290,
                0x5792C8, 0x5792E2, 0x5792F0, 0x579301)),
    0x579750: (0x5797D6, "5ef6416d38f7f49791c7c4e2579a86a5327d337a85d15117d5eefc8f89686260",
               (0x579780,)),
}
REGISTER_FLOW_TERMINATORS = {"jmp", "int", "int3", "into", "ud2", "sysenter", "syscall"}
# The verified CRT copy routines index some of their tables from a biased base.
SEALED_TABLE_FIRST_INDEX = {
    0x40532D: 1,
    0x405334: -4,
    0x4054A2: -7,
    0x4054BD: 1,
    0x406FED: 1,
    0x406FF4: -4,
    0x407162: -7,
    0x40717D: 1,
}
CRT_X87_DIVIDE_BRANCH = 0x56CB1D
CRT_X87_DIVIDE_TABLE = 0x5D2BDE


def address(value):
    return f"0x{value:08X}"


@dataclass(frozen=True)
class Section:
    name: str
    start: int
    size: int
    offset: int
    executable: bool
    mapped_size: int
    writable: bool = False

    def contains(self, start, size):
        return self.start <= start and start + size <= self.start + self.size


class PE32:
    def __init__(self, data):
        self.data = data
        header, = struct.unpack_from("<I", data, 0x3C)
        if data[:2] != b"MZ" or data[header:header + 4] != b"PE\0\0":
            raise ValueError("expected a PE image")
        machine, section_count, _, _, _, optional_size, _ = struct.unpack_from("<HHIIIHH", data, header + 4)
        optional = header + 24
        magic, = struct.unpack_from("<H", data, optional)
        if machine != 0x14C or magic != 0x10B or optional_size < 96:
            raise ValueError("expected an I386 PE32 image")

        self.base, = struct.unpack_from("<I", data, optional + 28)
        entry, = struct.unpack_from("<I", data, optional + 16)
        self.entry = self.base + entry
        count, = struct.unpack_from("<I", data, optional + 92)
        self.iat_start = self.iat_end = 0
        if count >= 13 and optional_size >= 96 + 8 * 13:
            rva, size = struct.unpack_from("<II", data, optional + 96 + 8 * 12)
            if rva and size:
                self.iat_start = self.base + rva
                self.iat_end = self.iat_start + size

        self.sections = []
        for index in range(section_count):
            start = optional + optional_size + 40 * index
            name, virtual_size, rva, raw_size, offset = struct.unpack_from("<8sIIII", data, start)
            flags, = struct.unpack_from("<I", data, start + 36)
            if offset + raw_size > len(data):
                raise ValueError("truncated PE section")
            mapped_size = virtual_size or raw_size
            self.sections.append(Section(
                name.rstrip(b"\0").decode("ascii"), self.base + rva,
                min(raw_size, mapped_size), offset, bool(flags & 0x20000000), mapped_size,
                bool(flags & 0x80000000),
            ))

    def section(self, start, size=1):
        return next((section for section in self.sections if section.contains(start, size)), None)

    def read(self, start, size):
        section = self.section(start, size)
        if section is None:
            return None
        offset = section.offset + start - section.start
        return self.data[offset:offset + size]


def merge_intervals(intervals):
    merged = []
    for start, end in sorted(intervals):
        if merged and start <= merged[-1][1]:
            merged[-1] = (merged[-1][0], max(merged[-1][1], end))
        else:
            merged.append((start, end))
    return merged


def original_ascii_name(image, pointer):
    raw = image.read(pointer, 64) if pointer else None
    if raw is None:
        return None
    name, terminator, _ = raw.partition(b"\0")
    if not terminator or not name or not name.isascii():
        return None
    return name.decode("ascii")


def original_alignment_only(raw):
    """Recognize complete MSVC x86 alignment encodings found between registered ranges."""
    multi_byte = (
        b"\x8b\xff",                      # mov edi, edi
        b"\x8d\x49\x00",                  # lea ecx, [ecx]
        b"\x8d\x64\x24\x00",              # lea esp, [esp]
        b"\x8d\xa4\x24\x00\x00\x00\x00",  # lea esp, [esp]
    )
    cursor = 0
    while cursor < len(raw):
        if raw[cursor] in (0x00, 0x90, 0xCC):
            cursor += 1
            continue
        for instruction in multi_byte:
            if raw.startswith(instruction, cursor):
                cursor += len(instruction)
                break
        else:
            return False
    return True


def executable_section_coverage(image, ranges):
    """Measure the union of verified code and data in file-backed executable sections."""
    merged = merge_intervals(ranges)
    result = []
    for section in image.sections:
        if not section.executable or section.size == 0:
            continue
        end = section.start + section.size
        spans = [(max(lo, section.start), min(hi, end))
                 for lo, hi in merged if lo < end and hi > section.start]
        cursor = section.start
        gaps = []
        covered = 0
        for lo, hi in spans + [(end, end)]:
            if cursor < lo:
                raw = image.read(cursor, lo - cursor)
                gaps.append({
                    "start": address(cursor),
                    "end": address(lo),
                    "padding_bytes_only": original_alignment_only(raw),
                })
            covered += hi - lo
            cursor = hi
        result.append({
            "name": section.name,
            "start": address(section.start),
            "end": address(end),
            "bytes": section.size,
            "verified_bytes": covered,
            "gaps": gaps,
        })
    return result


def immediate(insn):
    if insn.operands and insn.operands[0].type == X86_OP_IMM:
        return insn.operands[0].imm & 0xFFFFFFFF
    return None


def absolute_memory_address(operand):
    if operand.type != X86_OP_MEM:
        return None
    memory = operand.mem
    if memory.base or memory.index or memory.segment:
        return None
    return memory.disp & 0xFFFFFFFF


def is_base_relative_word(operand, base, offset):
    return (operand.type == X86_OP_MEM and operand.size == 4 and operand.mem.base == base
            and not operand.mem.index and not operand.mem.segment and operand.mem.disp == offset)


def register_move_origin(register, insn, previous, branch_targets, *, max_instructions=16):
    """Find a register's defining load and input operand on one decoded path."""
    site = insn.address
    for _ in range(max_instructions):
        if site in branch_targets:
            return None
        prior = previous.get(site)
        if (prior is None or prior.group(CS_GRP_CALL) or prior.group(CS_GRP_RET) or
                prior.mnemonic in ("jmp", "int", "int3", "into", "syscall", "sysenter", "ud2")):
            return None
        site = prior.address
        if prior.mnemonic == "mov":
            dest, source = prior.operands
            if dest.type == X86_OP_REG and dest.reg == register and source.size == 4:
                if source.type == X86_OP_REG:
                    register = source.reg
                    continue
                return prior, source
        parts = REGISTER_PARTS.get(insn.reg_name(register), ())
        if any(prior.reg_name(written) in parts for written in prior.regs_access()[1]):
            return None
    return None


def register_move_source(operand, insn, previous, branch_targets):
    if operand.type != X86_OP_REG or operand.size != 4:
        return None
    origin = register_move_origin(operand.reg, insn, previous, branch_targets)
    return origin[1] if origin else None


def westwood_com_interface_call(insn, previous, branch_targets):
    """Identify a stock service and vtable slot while the target is still dynamic."""
    operand = insn.operands[0]
    if insn.mnemonic != "call" or operand.type != X86_OP_MEM or operand.size != 4:
        return None
    method = operand.mem
    if not method.base or method.index or method.segment or method.disp < 0 or method.disp % 4:
        return None
    load = register_move_origin(method.base, insn, previous, branch_targets)
    if load is None:
        return None
    load_insn, vtable = load
    if (vtable.type != X86_OP_MEM or not vtable.mem.base or vtable.mem.index or
            vtable.mem.segment or vtable.mem.disp):
        return None
    obj = register_move_origin(vtable.mem.base, load_insn, previous, branch_targets)
    if obj is None:
        return None
    slot = absolute_memory_address(obj[1])
    interface = WESTWOOD_COM_OBJECTS.get(slot)
    if interface is None or method.disp > interface[1]:
        return None
    push = previous.get(insn.address)
    if push is not None and push.address == load_insn.address:
        push = previous.get(load_insn.address)
    if push is None or push.mnemonic != "push" or push.operands[0].type != X86_OP_REG or push.operands[0].size != 4:
        return None
    # The original ladder search loads the receiver before preparing its nine arguments.
    receiver = register_move_origin(push.operands[0].reg, push, previous, branch_targets, max_instructions=24)
    if receiver is None or receiver[0].address != obj[0].address:
        return None
    return interface[0], slot, method.disp


def immediate_callback_push(argument, site, previous, branch_targets, mapped_data, frame_local_size=0,
                            *, allow_imm8=False):
    """Find an immediate argument on one decoded path to a call."""
    immediate_opcodes = (0x68, 0x6A) if allow_imm8 else (0x68,)
    # Rectangle visitors can push a callback before filling all four
    # coordinates and initializing the visitor's scratch state.
    for _ in range(32):
        if site in branch_targets:
            return None
        insn = previous.get(site)
        if insn is None:
            return None
        site = insn.address
        if insn.mnemonic == "push" and insn.operands[0].size == 4:
            if argument == 0:
                return insn if insn.bytes[0] in immediate_opcodes else None
            argument -= 1
            continue
        if insn.mnemonic in NO_STACK_WRITES:
            continue

        dest = insn.operands[0] if insn.operands else None
        # In PE32, SETcc to a byte register cannot modify ESP or EBP.
        if insn.mnemonic.startswith("set") and dest is not None and dest.type == X86_OP_REG and dest.size == 1:
            continue
        if (insn.mnemonic == "mov" and dest.type == X86_OP_REG and dest.size == 2 and
                insn.reg_name(dest.reg) in ("ax", "bx", "cx", "dx", "si", "di")):
            continue
        if insn.mnemonic in ("mov", "fst", "fstp") and dest.type == X86_OP_MEM:
            memory = dest.mem
            if memory.index or memory.segment:
                return None
            start, end = memory.disp, memory.disp + dest.size
            if memory.base == X86_REG_ESP:
                slot = argument * 4
                if start < slot + 4 and slot < end:
                    return None
            elif frame_local_size and memory.base == X86_REG_EBP:
                if not -frame_local_size <= start < end <= 0:
                    return None
            elif memory.base or not any(lo <= start and end <= hi for lo, hi in mapped_data):
                return None
            continue
        if insn.mnemonic not in REGISTER_OPERATIONS or dest.type != X86_OP_REG or dest.size != 4:
            return None
        if frame_local_size and dest.reg == X86_REG_EBP:
            return None
        if dest.reg != X86_REG_ESP:
            continue
        if insn.mnemonic != "sub":
            return None
        size = insn.operands[1]
        if size.type != X86_OP_IMM or size.imm != 4:
            return None
        # Some radius values are written by the x87 store into a reserved slot.
        if argument == 0:
            return None
        argument -= 1
    return None


def range_bytes(image, record, executable):
    start = int(record["address"], 16)
    size = record["size"]
    section = image.section(start, size)
    data = image.read(start, size)
    if size <= 0 or section is None or section.executable != executable:
        raise ValueError(f"{record['name']} is outside its expected PE section")
    if hashlib.sha256(data).hexdigest() != record["sha256"]:
        raise ValueError(f"{record['name']} at {address(start)} has a range hash mismatch")
    return start, data


def callback_sites(image, start, data, record):
    stride = record["callback_table_stride"]
    indexed = record.get("callback_table_indexed", False)
    first_offset, min_stride, min_rows = (0, 4, 1) if indexed else (4, 8, 2)
    offsets = record.get("callback_table_offsets") or [first_offset]
    if stride < min_stride or stride % 4 or len(data) < min_rows * stride or len(data) % stride or any(
        offset < first_offset or offset % 4 or offset + 4 > stride for offset in offsets
    ):
        raise ValueError(f"{record['name']} has invalid callback table rows")
    name_terminated = record.get("callback_table_name_terminated", False)
    end = len(data)
    if indexed:
        if name_terminated:
            raise ValueError(f"{record['name']} cannot have a null-name terminator in an indexed callback table")
    else:
        end -= stride
        terminator = data[end:]
        if name_terminated:
            if any(struct.unpack_from("<I", terminator, offset)[0] for offset in [0, *offsets]):
                raise ValueError(f"{record['name']} has an invalid null-name callback terminator")
        elif any(terminator):
            raise ValueError(f"{record['name']} is not a terminated original callback table")
    for row in range(0, end, stride):
        if not indexed:
            name, = struct.unpack_from("<I", data, row)
            section = image.section(name)
            if section is None or section.executable or image.read(name, 1) == b"\0":
                raise ValueError(f"{record['name']} has an invalid callback name pointer")
        for offset in offsets:
            callback, = struct.unpack_from("<I", data, row + offset)
            if callback:
                yield callback, start + row + offset


def console_command_callback_sites(image, data_records):
    tables = {int(record["address"], 16): record for record in data_records
              if not record.get("executable_section")}
    if CONSOLE_COMMAND_ROOT not in tables:
        return
    for start, (size, digest) in CONSOLE_COMMAND_PROOF_WINDOWS.items():
        code = image.read(start, size)
        if code is None or hashlib.sha256(code).hexdigest() != digest:
            raise ValueError(f"original console dispatcher mismatch at {address(start)}")

    pending = [CONSOLE_COMMAND_ROOT]
    visited = set()
    while pending:
        start = pending.pop()
        if start in visited:
            continue
        visited.add(start)
        record = tables.get(start)
        if record is None:
            raise ValueError(f"unverified console command table at {address(start)}")
        _, data = range_bytes(image, record, False)
        stride = 24
        yield from callback_sites(image, start, data, {
            "name": record["name"],
            "callback_table_stride": stride,
            "callback_table_offsets": [20],
            "callback_table_name_terminated": True,
        })
        for _, _, _, _, submenu, callback in struct.iter_unpack("<6I", data[:-stride]):
            if submenu:
                if callback:
                    raise ValueError(f"{record['name']} has a callback in a submenu row")
                pending.append(submenu)


def switch_destinations(image, jump, previous, sealed_tables, inside_code):
    operand = jump.operands[0]
    if operand.type != X86_OP_MEM:
        return ()
    table = operand.mem
    if table.base or table.segment or not table.index or table.scale != 4:
        return ()
    first = SEALED_TABLE_FIRST_INDEX.get(jump.address, 0)
    table_start = (table.disp + 4 * first) & 0xFFFFFFFF
    if table_start == CRT_X87_DIVIDE_TABLE:
        mask = previous.get(jump.address)
        if (jump.address != CRT_X87_DIVIDE_BRANCH or jump.reg_name(table.index) != "eax" or
                mask is None or mask.bytes != b"\x83\xe0\x3f"):
            return ()
    destinations = sealed_tables.get(table_start, ())
    if destinations and all(inside_code(dest) for dest in destinations):
        return destinations

    index = table.index
    lookup = previous.get(jump.address)
    selector = None
    guard = lookup
    if lookup is not None and lookup.mnemonic in ("mov", "movzx"):
        dest, src = lookup.operands
        if (dest.type != X86_OP_REG or src.type != X86_OP_MEM or src.size != 1 or
                not src.mem.base or src.mem.index or src.mem.segment):
            return ()
        guard = previous.get(lookup.address)
        if lookup.mnemonic == "mov":
            if LOW_BYTE_REGISTERS.get(lookup.reg_name(index)) != lookup.reg_name(dest.reg):
                return ()
            if guard is None or guard.mnemonic != "xor" or any(
                op.type != X86_OP_REG or op.reg != index for op in guard.operands
            ):
                return ()
            guard = previous.get(guard.address)
        elif dest.reg != index:
            return ()
        index = src.mem.base
        selector = src.mem.disp

    if guard is None or guard.mnemonic not in ("ja", "jae"):
        return ()
    compare = previous.get(guard.address)
    if compare is None or compare.mnemonic != "cmp":
        return ()
    left, right = compare.operands
    if left.type != X86_OP_REG or left.reg != index or right.type != X86_OP_IMM:
        return ()
    count = right.imm + int(guard.mnemonic == "ja")
    if not 2 <= count <= 256:
        return ()

    if selector is not None:
        choices = image.read(selector, count)
        if choices is None:
            return ()
        table_count = max(choices) + 1
    else:
        table_count = count
    data = image.read(table.disp, 4 * table_count)
    if data is None:
        return ()

    destinations = struct.unpack(f"<{table_count}I", data)
    for dest in destinations:
        if (not inside_code(dest) or table.disp <= dest < table.disp + len(data) or
                (selector is not None and selector <= dest < selector + count)):
            return ()
    return destinations


def msvc_vtable_slots(image, start, data):
    if not 12 <= len(data) <= 132 or len(data) % 4:
        return ()
    locator, *slots = struct.unpack(f"<{len(data) // 4}I", data)
    section = image.section(locator, 20)
    if section is None or section.executable or section.writable:
        return ()
    signature, offset, construction, type_desc, hierarchy = struct.unpack("<5I", image.read(locator, 20))
    if (signature, offset, construction) != (0, 0, 0):
        return ()
    type_section = image.section(type_desc, 12)
    class_section = image.section(hierarchy, 16)
    if type_section is None or type_section.executable or class_section is None:
        return ()
    if class_section.executable or class_section.writable:
        return ()
    length = min(128, type_section.start + type_section.size - type_desc - 8)
    type_name, terminator, _ = image.read(type_desc + 8, length).partition(b"\0")
    if not terminator or not type_name.isascii() or not type_name.startswith((b".?AV", b".?AU")):
        return ()
    sig, attributes, count, array = struct.unpack("<4I", image.read(hierarchy, 16))
    if sig or attributes & ~7 or not 1 <= count <= 32:
        return ()
    base_array = image.read(array, 4 * count)
    if base_array is None:
        return ()
    first, = struct.unpack_from("<I", base_array)
    root = image.read(first, 8)
    if root is None or struct.unpack("<2I", root) != (type_desc, count - 1):
        return ()
    for target in slots:
        section = image.section(target)
        if section is None or not section.executable:
            return ()
    return slots


# A verified fixture can read an instruction's bytes as a value. Such a
# record remains SHA-bound without excluding the original instructions.
EXECUTABLE_READ_VIEWS = {
    0x576658: (8, "d80533d6d7a6cdf63d50b40cf8c618e002de57a39e35de58529d137eb2c61fd8"),
}


def raster_register_calls(start, reached, register):
    """Associate original raster calls with slots on every incoming path."""
    parts = REGISTER_PARTS[register]
    incoming = {start: {None}}
    pending = [start]

    def tracked_call(insn):
        if not insn.group(CS_GRP_CALL):
            return False
        operand = insn.operands[0]
        return operand.type == X86_OP_REG and insn.reg_name(operand.reg) == register

    while pending:
        site = pending.pop()
        insn = reached[site]
        if insn.group(CS_GRP_RET):
            continue
        outs = incoming[site]
        writes_register = any(insn.reg_name(reg) in parts for reg in insn.regs_access()[1])
        if writes_register or (insn.group(CS_GRP_CALL) and not tracked_call(insn)):
            slot = None
            if insn.mnemonic == "mov":
                dest, source = insn.operands
                if dest.type == X86_OP_REG and insn.reg_name(dest.reg) == register:
                    slot = absolute_memory_address(source)
            outs = {slot if slot in RASTER_SPAN_SLOTS else None}

        following = insn.address + insn.size
        successors = [following]
        if insn.group(CS_GRP_JUMP):
            dest = immediate(insn)
            if dest is None:
                return {}
            successors = [dest] if insn.mnemonic == "jmp" else [following, dest]
        for next_site in successors:
            if next_site not in reached:
                return {}
            past = incoming.get(next_site, set())
            merged = past | outs
            if merged != past:
                incoming[next_site] = merged
                pending.append(next_site)

    return {
        site: slots for site, slots in incoming.items()
        if None not in slots and tracked_call(reached[site])
    }


class EntrySearch:
    def __init__(self, image, manifest):
        self.image = image
        self.disassembler = Cs(CS_ARCH_X86, CS_MODE_32)
        self.disassembler.detail = True
        self.entries = defaultdict(lambda: defaultdict(set))
        self.names = defaultdict(list)
        self.verification_names = defaultdict(list)
        self.code = []
        self.decoded_instructions = {}
        self.executable_data = []
        self.sealed_tables = {}
        self.sealed_readonly_data = {}
        self.sealed_msvc_vtables = {}
        self.switches = {}
        self.indirect = {}
        self.indexed_callback_fields = {}
        self.indexed_callback_calls = {}
        self.westwood_com_interface_calls = {}
        self.indirect_slots = set()
        self.import_thunks = {}
        self.register_import_observations = defaultdict(lambda: defaultdict(set))
        self.resolved_register_branches = set()
        self.raster_register_call_slots = {}
        self.renderer_call_slot_observations = defaultdict(set)
        self.game_loop_argument_pushes = defaultdict(set)
        self.callback_argument_pushes = defaultdict(set)
        self.reviewed_absolute_writes = defaultdict(set)
        self.reviewed_call_targets = {kind: {} for kind, *_ in REVIEWED_CALLBACK_CHOICES.values()}
        self.drawable_update_installations = {}
        self.vqa_callback_installations = defaultdict(dict)
        self.vqa_buffer_allocator_calls = set()
        self.vqa_buffer_operation_arguments = {}
        self.callback_stores = {}
        self.jumps = defaultdict(set)
        self.conditional_jumps = defaultdict(set)
        self.internal_jump_joins = defaultdict(set)
        self.mapped_data = [
            (section.start, section.start + section.mapped_size)
            for section in image.sections if not section.executable
        ]
        self.writable_data = [
            (section.start, section.start + section.mapped_size)
            for section in image.sections if section.writable and not section.executable
        ]
        ranges, callback_tables = [], []
        for record in manifest["data"]:
            executable = record.get("executable_section", False)
            start, data = range_bytes(image, record, executable)
            if executable:
                span = (start, start + len(data))
                self.executable_data.append(span)
                if EXECUTABLE_READ_VIEWS.get(start) != (len(data), record["sha256"]):
                    ranges.append(span)
                    if len(data) % 4 == 0 and 8 <= len(data) <= 1024:
                        self.sealed_tables[start] = struct.unpack(f"<{len(data) // 4}I", data)
            elif start == CRT_X87_DIVIDE_TABLE and len(data) == 64 * 4:
                self.sealed_tables[start] = struct.unpack("<64I", data)
            section = image.section(start, len(data))
            if not executable and not section.writable and 12 <= len(data) <= 768 and len(data) % 12 == 0:
                self.sealed_readonly_data[start] = data
            if not executable and not section.writable:
                slots = msvc_vtable_slots(image, start, data)
                if slots:
                    self.sealed_msvc_vtables[start + 4] = slots
            if "callback_table_stride" in record:
                callback_tables.append((start, data, record))
        self.data_ranges = merge_intervals(ranges)
        self.data_starts = [start for start, _ in self.data_ranges]

        for record in manifest["functions"]:
            start, data = range_bytes(image, record, True)
            self.code.append((start, start + len(data)))
            self.names[start].append(record["name"])
            if evidence := record.get("evidence"):
                self.verification_names[start].extend(item["name"] for item in evidence)
            if len(data) >= 6 and data[:2] == b"\xff\x25":
                slot, = struct.unpack_from("<I", data, 2)
                if self.is_import_slot(slot):
                    self.import_thunks[start] = slot
            if site := record.get("direct_call_site"):
                call = self.instruction(int(site, 16))
                if (call is None or call.bytes[0] != 0xE8 or immediate(call) != start or
                        start == call.address + call.size or self.touches_data(call.address, call.address + call.size)):
                    raise ValueError(f"{record['name']} has an invalid declared call site")
                self.add_entry(start, "direct_calls", int(site, 16))
            if site := record.get("tail_jump_site"):
                jump = self.instruction(int(site, 16))
                if (jump is None or jump.bytes[0] != 0xE9 or immediate(jump) != start or
                        start == jump.address + jump.size or self.touches_data(jump.address, jump.address + jump.size)):
                    raise ValueError(f"{record['name']} has an invalid declared tail jump site")
                self.add_entry(start, "tail_jumps", int(site, 16))
            if registration := record.get("window_callback_registration"):
                if not self.verify_window_callback(start, registration):
                    raise ValueError(f"{record['name']} has an invalid declared window callback")
                self.add_entry(start, "window_callbacks", int(registration["push_site"], 16))
        self.add_jump_continuations(manifest.get("jump_continuations", ()))
        for start, data, record in callback_tables:
            for destination, site in callback_sites(image, start, data, record):
                if not self.add_entry(destination, "table_callbacks", site):
                    raise ValueError(f"{record['name']} has a callback outside original code")
            indexed = record.get("callback_table_indexed", False)
            stride = record["callback_table_stride"]
            rows = len(data) // stride - (0 if indexed else 1)
            for offset in record.get("callback_table_offsets") or (0 if indexed else 4,):
                self.indexed_callback_fields[start + offset] = (start, stride, rows)
        self.console_command_callbacks = tuple(console_command_callback_sites(image, manifest["data"]))
        for destination, site in self.console_command_callbacks:
            if not self.add_entry(destination, "table_callbacks", site):
                raise ValueError(f"console command callback outside original code at {address(site)}")
        if not self.add_entry(image.entry, "pe_entry", image.entry):
            raise ValueError("PE entry point is outside original code")

    def add_jump_continuations(self, continuations):
        def covered(start, end):
            return not self.touches_data(start, end) and any(lo <= start and end <= hi for lo, hi in self.code)

        branch_sites = set()
        for record in continuations:
            target = int(record["address"], 16)
            name = record["name"]
            if target in self.internal_jump_joins or not record["sites"] or not covered(target, target + 1):
                raise ValueError(f"{name} has an invalid or duplicate jump continuation target")
            for original in record["sites"]:
                site = int(original, 16)
                jump = self.instruction(site)
                if (site in branch_sites or site == target or jump is None or jump.bytes[0] not in (0xEB, 0xE9)
                        or immediate(jump) != target or site + jump.size == target or not covered(site, site + jump.size)):
                    raise ValueError(f"{name} has an invalid or duplicate jump continuation site {original}")
                branch_sites.add(site)
                self.internal_jump_joins[target].add(site)

    def reviewed_callback_window_push(self, start, call, argument, branch_targets, *, allow_imm8=False):
        proof = REVIEWED_CALLBACK_ARGUMENT_WINDOWS.get((start, call, argument))
        if proof is None:
            return None
        begin, push, digest, *reviewed_branches = proof
        incoming = {
            (source, target)
            for target, sources in branch_targets.items() if begin < target <= call
            for source in sources
        }
        if incoming != set(reviewed_branches):
            return None
        call_insn = self.instruction(call)
        if call_insn is None or call_insn.mnemonic != "call":
            return None
        code = self.image.read(begin, call + call_insn.size - begin)
        if code is None or hashlib.sha256(code).hexdigest() != digest:
            return None
        insn = self.instruction(push)
        opcodes = (0x68, 0x6A) if allow_imm8 else (0x68,)
        return insn if insn is not None and insn.bytes[0] in opcodes else None

    def touches_data(self, start, end):
        index = bisect_left(self.data_starts, end) - 1
        return index >= 0 and start < self.data_ranges[index][1]

    def add_entry(self, destination, source, site):
        section = self.image.section(destination)
        if section is None or not section.executable or self.touches_data(destination, destination + 1):
            return False
        self.entries[destination][source].add(site)
        return True

    @lru_cache(maxsize=16384)
    def instruction(self, va):
        section = self.image.section(va)
        if section is None or not section.executable:
            return None
        size = min(15, section.start + section.size - va)
        return next(self.disassembler.disasm(self.image.read(va, size), va, count=1), None)

    def verify_window_callback(self, destination, registration):
        push_site = int(registration["push_site"], 16)
        call_site = int(registration["call_site"], 16)
        if call_site - push_site < 6 or self.touches_data(push_site, call_site + 5):
            return False
        call = self.instruction(call_site)
        push = self.instruction(push_site)
        if (call is None or call.bytes[0] != 0xE8 or push is None or push.bytes[0] != 0x68 or
                immediate(push) != destination):
            return False
        slots = WINDOW_CALLBACK_ARGUMENTS.get(immediate(call))
        if not slots or call_site - push_site > (slots[-1] + 2) * 5:
            return False
        cursor = push_site + push.size
        count = 0
        while cursor < call_site:
            arg = self.instruction(cursor)
            if arg is None:
                return False
            opcode = arg.bytes[0]
            if opcode == 0xA3:
                target, = struct.unpack_from("<I", arg.bytes, 1)
                if not any(start <= target and target + 4 <= end for start, end in self.writable_data):
                    return False
            elif 0x50 <= opcode <= 0x57 or opcode in (0x68, 0x6A):
                count += 1
            else:
                return False
            cursor += arg.size
        return count in slots and cursor == call_site

    def add_callback_arguments(self, source, arguments, site, previous, branch_targets):
        for index in arguments:
            push = immediate_callback_push(index, site, previous, branch_targets, self.mapped_data)
            if push is not None:
                self.add_entry(immediate(push), source, push.address)

    def script_group_visitor_push(self, site, previous, branch_targets):
        """Follow the visitor argument that survives the original group lookup."""
        result, cleanup, lookup = (previous.get(end) for end in (site, site - 1, site - 4))
        if (result is None or result.bytes != b"\x50" or cleanup is None or cleanup.bytes != b"\x83\xc4\x04" or
                lookup is None or lookup.mnemonic != "call" or immediate(lookup) != SCRIPT_GROUP_LOOKUP_WINDOW[0] or
                not self.matches_code_windows((SCRIPT_GROUP_LOOKUP_WINDOW,))):
            return None
        group_id = previous.get(lookup.address)
        if group_id is not None and group_id.mnemonic == "mov":
            # Some builtins save a local while the lookup ID, group kind,
            # visitor and visitor context are on top of the stack.
            dest = group_id.operands[0]
            if dest.type != X86_OP_MEM or not is_base_relative_word(dest, X86_REG_ESP, dest.mem.disp) or dest.mem.disp < 16:
                return None
            group_id = previous.get(group_id.address)
        if group_id is None or group_id.mnemonic != "push":
            return None
        kind = previous.get(group_id.address)
        if kind is None or kind.mnemonic != "push" or immediate(kind) not in (0, 1, 2):
            return None
        visitor = previous.get(kind.address)
        if visitor is None or visitor.bytes[0] != 0x68 or any(visitor.address < target <= site for target in branch_targets):
            return None
        return visitor

    def add_function_pointer_argument(self, start, site, source, argument, previous, branch_targets, *, allow_imm8=False):
        # The light-grid caller keeps its rectangle above the saved
        # registers and outgoing arguments in a 0x24-byte frame.
        frame_local_size = 0
        if (start, site) == (0x468F80, 0x46912B) and self.image.read(start, 6) == bytes.fromhex("55 8B EC 83 EC 24"):
            frame_local_size = 0x24
        push = immediate_callback_push(argument, site, previous, branch_targets, self.mapped_data, frame_local_size,
                                       allow_imm8=allow_imm8)
        if push is None:
            push = self.reviewed_callback_window_push(start, site, argument, branch_targets, allow_imm8=allow_imm8)
        if push is None and source == "script_group_visitor_callbacks":
            push = self.script_group_visitor_push(site, previous, branch_targets)
        if push is not None:
            self.add_entry(immediate(push), source, push.address)
        return push

    def add_crt_range_callbacks(self, site, previous, branch_targets):
        begin = immediate_callback_push(0, site, previous, branch_targets, self.mapped_data)
        end = immediate_callback_push(1, site, previous, branch_targets, self.mapped_data)
        if begin is None or end is None:
            return
        start, limit = immediate(begin), immediate(end)
        size = limit - start
        if size <= 0 or size % 4:
            return
        section = self.image.section(start, size)
        if (section is None or section.executable or
                (start < self.image.iat_end and self.image.iat_start < limit)):
            return
        slots = struct.iter_unpack("<I", self.image.read(start, size))
        for index, (destination,) in enumerate(slots):
            if destination:
                self.add_entry(destination, "crt_range_callbacks", start + index * 4)

    def has_callback_index_multiplier(self, register, factor, site, previous, branch_targets):
        if register == X86_REG_ESP:
            return False
        for _ in range(4):
            if site in branch_targets:
                return False
            insn = previous.get(site)
            if insn is None:
                return False
            if insn.mnemonic == "shl":
                dest, amount = insn.operands
                return (factor & (factor - 1) == 0 and dest.type == X86_OP_REG and dest.reg == register and
                        dest.size == 4 and amount.type == X86_OP_IMM and amount.imm == factor.bit_length() - 1)
            if insn.mnemonic == "lea":
                dest, source = insn.operands
                return (dest.type == X86_OP_REG and dest.reg == register and dest.size == 4 and
                        source.type == X86_OP_MEM and not source.mem.segment and not source.mem.disp and
                        source.mem.base == register and source.mem.index == register and source.mem.scale + 1 == factor)
            if insn.mnemonic not in ("push", "nop"):
                if insn.mnemonic != "mov" or absolute_memory_address(insn.operands[0]) is None:
                    return False
            site = insn.address
        return False

    def record_indexed_callback_call(self, site, load, source, previous, branch_targets):
        if source.type != X86_OP_MEM or source.size != 4 or source.mem.segment:
            return
        field = source.mem.disp & 0xFFFFFFFF
        table = self.indexed_callback_fields.get(field)
        if table is None:
            return
        start, stride, rows = table
        if source.mem.base and source.mem.index:
            return
        register = source.mem.base or source.mem.index
        scale = source.mem.scale if source.mem.index else 1
        factor, remainder = divmod(stride, scale)
        if not register or remainder:
            return
        if factor != 1 and not self.has_callback_index_multiplier(
            register, factor, load.address, previous, branch_targets
        ):
            return
        proof = {"table": address(start), "slots": rows}
        if stride != 4:
            proof.update(stride=stride, field_offset=field - start)
        self.indexed_callback_calls[site] = proof

    def record_window_class_procedure(self, call, previous, branch_targets):
        proof = WINDOW_CLASS_PROCEDURE_STORES.get(call.address)
        if proof is None:
            return
        store_address, digest = proof
        if any(store_address < target <= call.address for target in branch_targets):
            return
        code = self.image.read(store_address, call.address + call.size - store_address)
        if code is None or hashlib.sha256(code).hexdigest() != digest:
            return
        push = previous.get(call.address)
        class_address = immediate(push) if push is not None and push.mnemonic == "push" else None
        if class_address is None or not any(lo <= class_address and class_address + 48 <= hi
                                            for lo, hi in self.writable_data):
            return
        store = self.instruction(store_address)
        if store is None or store.mnemonic != "mov" or store.operands[0].size != 4:
            return
        destination, procedure = store.operands
        if absolute_memory_address(destination) == class_address + 8 and procedure.type == X86_OP_IMM:
            self.add_entry(procedure.imm & 0xFFFFFFFF, "native_window_procedure_callbacks", store.address)

    def indirect_site(self, insn, previous, branch_targets):
        if external := westwood_com_interface_call(insn, previous, branch_targets):
            self.westwood_com_interface_calls[insn.address] = external
        operand = insn.operands[0]
        load, source = insn, operand
        is_call = insn.mnemonic == "call"
        if operand.type == X86_OP_REG and operand.size == 4:
            origin = register_move_origin(operand.reg, insn, previous, branch_targets)
            if origin is not None:
                load, source = origin
                if source.type == X86_OP_IMM and self.add_entry(
                    source.imm & 0xFFFFFFFF, "register_branch_callbacks", insn.address
                ):
                    self.resolved_register_branches.add(insn.address)
                    if is_call:
                        self.renderer_call_slot_observations[insn.address].add(None)
                    return
        slot = absolute_memory_address(source)
        if is_call:
            self.record_indexed_callback_call(insn.address, load, source, previous, branch_targets)
            # A failed provenance check in an overlapping range must not
            # silently turn into a single-slot observation.
            if operand.size != 4 or source.size != 4 or slot not in REVIEWED_RENDERER_SLOT_STORES:
                self.renderer_call_slot_observations[insn.address].add(None)
            else:
                self.renderer_call_slot_observations[insn.address].add(slot)
        elif operand.type == X86_OP_MEM and operand.size == 4 and slot in REVIEWED_RENDERER_SLOT_STORES:
            self.renderer_call_slot_observations[insn.address].add(slot)
        if slot is not None:
            if self.image.iat_start <= slot < self.image.iat_end:
                if slot == SET_WINDOW_LONG_A_SLOT and insn.mnemonic == "call":
                    push = immediate_callback_push(2, insn.address, previous, branch_targets, self.mapped_data)
                    if push is not None:
                        index = self.instruction(push.address + push.size)
                        if index is not None and index.mnemonic == "push" and immediate(index) == GWL_WNDPROC:
                            self.add_entry(immediate(push), "native_window_procedure_callbacks", push.address)
                elif slot == REGISTER_CLASS_EX_A_SLOT and insn.mnemonic == "call":
                    self.record_window_class_procedure(insn, previous, branch_targets)
                elif slot == TIME_SET_EVENT_SLOT and insn.mnemonic == "call":
                    # In the original function callback modes the third argument
                    # is a routine. Event notification modes pass a handle there.
                    flags = immediate_callback_push(4, insn.address, previous, branch_targets, self.mapped_data,
                                                    allow_imm8=True)
                    if flags is not None and immediate(flags) in (0, 1):
                        push = immediate_callback_push(2, insn.address, previous, branch_targets, self.mapped_data)
                        if push is not None:
                            self.add_entry(immediate(push), "winmm_timer_callbacks", push.address)
                elif insn.mnemonic == "call" and (arguments := MILES_CALLBACK_ARGUMENTS.get(slot)):
                    self.add_callback_arguments("miles_audio_callbacks", arguments, insn.address,
                                                previous, branch_targets)
                return
            if operand.size == 4:
                self.indirect_slots.add(slot)
        self.indirect[insn.address] = insn.mnemonic

    def is_import_slot(self, slot):
        if slot is None or slot % 4 or not self.image.iat_start <= slot <= self.image.iat_end - 4:
            return False
        thunk = self.image.read(slot, 4)
        return thunk is not None and any(thunk)

    def import_operand_slot(self, insn, operand, registers):
        if operand.size != 4:
            return None
        if operand.type == X86_OP_REG:
            return registers.get(insn.reg_name(operand.reg))
        slot = absolute_memory_address(operand)
        return slot if self.is_import_slot(slot) else None

    def import_register_states(self, start, reached, branch_targets, preserved_calls):
        # Only follow a closed, decoded flow. An unanalyzed branch can enter
        # the same block without executing the original register load.
        successors = defaultdict(set)
        roots = {start}
        for target, sources in branch_targets.items():
            if target not in reached:
                return {}
            if None in sources:
                roots.add(target)
            for site in sources - {None}:
                successors[site].add(target)
        for site, insn in reached.items():
            if insn.group(CS_GRP_JUMP) and not successors[site]:
                if insn.mnemonic != "jmp" or self.import_operand_slot(insn, insn.operands[0], {}) is None:
                    return {}
            following = site + insn.size
            if following in reached and not insn.group(CS_GRP_RET) and insn.mnemonic not in REGISTER_FLOW_TERMINATORS:
                successors[site].add(following)

        states = {root: {} for root in roots if root in reached}
        pending = deque(states)
        while pending:
            site = pending.popleft()
            insn = reached[site]
            incoming = states[site]
            outgoing = incoming.copy()
            for reg in insn.regs_access()[1]:
                outgoing.pop(REGISTER_FAMILY.get(insn.reg_name(reg)), None)
            if insn.mnemonic == "mov":
                destination, source = insn.operands
                if destination.type == X86_OP_REG and destination.size == 4:
                    if slot := self.import_operand_slot(insn, source, incoming):
                        outgoing[insn.reg_name(destination.reg)] = slot
            elif insn.group(CS_GRP_CALL):
                slot = self.import_thunks.get(immediate(insn)) or self.import_operand_slot(
                    insn, insn.operands[0], incoming,
                )
                if slot or site in preserved_calls:
                    # These calls preserve the Windows x86 nonvolatile registers.
                    outgoing = {reg: value for reg, value in outgoing.items() if reg not in IAT_VOLATILE_REGISTERS}
                else:
                    outgoing = {}

            for target in successors[site]:
                previous = states.get(target)
                merged = outgoing if previous is None else {
                    reg: slot for reg, slot in previous.items() if outgoing.get(reg) == slot
                }
                if previous != merged:
                    states[target] = merged
                    pending.append(target)
        return states

    def record_register_import_calls(self, start, end, reached, branch_targets):
        calls = [
            insn for site, insn in reached.items()
            if site in self.indirect and insn.mnemonic == "call" and
            insn.operands[0].type == X86_OP_REG and insn.operands[0].size == 4
        ]
        if not calls:
            return
        preserved_calls = ()
        if proof := REGISTER_IMPORT_PRESERVATION_WINDOWS.get(start):
            limit, digest, sites = proof
            if end == limit and self.matches_code_windows(((start, limit, digest),)):
                preserved_calls = sites
        states = self.import_register_states(start, reached, branch_targets, preserved_calls)
        for insn in calls:
            slot = self.import_operand_slot(insn, insn.operands[0], states.get(insn.address, {}))
            self.register_import_observations[insn.address][start].add(slot)

    def verified_register_import_calls(self):
        result = {}
        for site, contexts in self.register_import_observations.items():
            # An overlapping byte range is not itself evidence of an alternate
            # entry. Prefer the contexts reached by original calls or callbacks.
            choices = [slots for start, slots in contexts.items() if start in self.entries] or contexts.values()
            slots = set().union(*choices)
            if len(slots) == 1 and None not in slots:
                result[site] = next(iter(slots))
        return result

    def add_manual_exception_frame_callback(self, install, previous, branch_targets):
        def pair(insn, mnemonic):
            if insn is not None and insn.mnemonic == mnemonic and len(insn.operands) == 2:
                return insn.operands
            return ()

        def eax(insn, operand):
            return operand.type == X86_OP_REG and insn.reg_name(operand.reg) == "eax"

        def fs_head(insn, operand):
            if operand.type != X86_OP_MEM or operand.size != 4:
                return False
            m = operand.mem
            return not (m.base or m.index or m.disp) and insn.reg_name(m.segment) == "fs"

        def frame_offset(insn, operand):
            if operand.type != X86_OP_MEM:
                return None
            m = operand.mem
            if not (m.index or m.segment) and insn.reg_name(m.base) == "ebp":
                return m.disp
            return None

        def predecessor(insn):
            if insn is not None and insn.address not in branch_targets:
                return previous.get(insn.address)
            return None

        # The compiler publishes {previous head, handler, ...} at FS:[0].
        # Match both the saved old head and the address of that same frame record.
        inst = pair(install, "mov")
        if not inst or not fs_head(install, inst[0]):
            return
        link = inst[1]
        if link.type == X86_OP_REG and install.reg_name(link.reg) == "esp":
            save = predecessor(install)
            if save is None or save.mnemonic != "push" or not fs_head(save, save.operands[0]):
                return
            handler = predecessor(save)
            if handler is not None and handler.mnemonic == "push" and handler.bytes[0] == 0x68:
                self.add_entry(immediate(handler), "stack_exception_frame_callbacks", handler.address)
            return
        if not eax(install, link):
            return
        locate = predecessor(install)
        load_address = pair(locate, "lea")
        if not load_address or not eax(locate, load_address[0]):
            return
        offset = frame_offset(locate, load_address[1])
        if offset is None or offset > -8 or offset % 4:
            return
        save = predecessor(locate)
        frame_head = pair(save, "mov")
        if not frame_head or frame_offset(save, frame_head[0]) != offset or not eax(save, frame_head[1]):
            return
        read = predecessor(save)
        old_head = pair(read, "mov")
        if not old_head or not eax(read, old_head[0]) or not fs_head(read, old_head[1]):
            return

        slot = offset + 4
        cursor = read
        for _ in range(24):
            cursor = predecessor(cursor)
            if cursor is None or cursor.mnemonic not in ("mov", "add", "and", "sub", "inc", "dec", "xor"):
                return
            loc = cursor.operands[0]
            if loc.type == X86_OP_REG:
                if cursor.reg_name(loc.reg) in REGISTER_PARTS["ebp"]:
                    return
                continue
            address = frame_offset(cursor, loc)
            if address is None:
                return
            if address + loc.size <= slot or address >= slot + 4:
                continue
            operands = pair(cursor, "mov")
            if address == slot and loc.size == 4 and operands and operands[1].type == X86_OP_IMM:
                self.add_entry(operands[1].imm & 0xFFFFFFFF, "manual_exception_frame_callbacks", cursor.address)
            return

    def add_msvc_vtable_callbacks(self, insn):
        if insn.mnemonic != "mov" or len(insn.operands) != 2:
            return
        dest, source = insn.operands
        if dest.type != X86_OP_MEM or dest.size != 4 or not dest.mem.base or dest.mem.index or dest.mem.segment:
            return
        if source.type != X86_OP_IMM:
            return
        table = source.imm & 0xFFFFFFFF
        slots = self.sealed_msvc_vtables.get(table)
        if not slots or any(self.touches_data(a, a + 1) for a in slots):
            return
        for index, target in enumerate(slots):
            self.add_entry(target, "msvc_vtable_callbacks", table + 4 * index)

    def record_update_callback_store(self, insn):
        proof = REVIEWED_UPDATE_CALLBACK_STORES.get(insn.address)
        if proof is None:
            return
        offset, base, kind = proof
        dest, source = insn.operands
        if (dest.type != X86_OP_MEM or dest.size != 4 or dest.mem.disp != offset or
                not dest.mem.base or insn.reg_name(dest.mem.base) != base or
                dest.mem.index or dest.mem.segment or source.type != X86_OP_IMM):
            return
        target = source.imm & 0xFFFFFFFF
        if self.add_entry(target, kind, insn.address) and kind != "server_object_update_callbacks":
            self.drawable_update_installations[insn.address] = (offset, target)

    def record_callback_store(self, insn, previous, branch_targets):
        destination, value = insn.operands
        if destination.size != 4:
            return
        slot = absolute_memory_address(destination)
        if slot is None or not any(lo <= slot and slot + 4 <= hi for lo, hi in self.writable_data):
            return
        kind = "global_callbacks"
        if value.type == X86_OP_REG:
            value = register_move_source(value, insn, previous, branch_targets)
            kind = "register_global_callbacks"
        if value is not None and value.type == X86_OP_IMM:
            target = value.imm & 0xFFFFFFFF
            self.callback_stores[insn.address] = (slot, target, kind)
            if PIXEL_CONVERSION_CALLBACK_STORES.get(insn.address) == slot:
                self.add_entry(target, "pixel_conversion_callbacks", insn.address)
            if RENDER_SPAN_CALLBACK_STORES.get(insn.address) == slot:
                self.add_entry(target, "render_span_callbacks", insn.address)
            if RECTANGLE_CALLBACK_STORES.get(insn.address) == slot:
                self.add_entry(target, "rectangle_drawing_callbacks", insn.address)
            if CURSOR_RENDER_CALLBACK_STORES.get(insn.address) == slot:
                self.add_entry(target, "cursor_render_callbacks", insn.address)

    def record_reviewed_callback_calls(self, start, end, reached):
        proof = REVIEWED_CALLBACK_CHOICES.get(start)
        if proof is None:
            return
        kind, reviewed_end, digest, stores, calls = proof
        if end != reviewed_end:
            return
        code = self.image.read(start, end - start)
        if code is None or hashlib.sha256(code).hexdigest() != digest:
            return

        def matches_location(insn, operand, location):
            if operand.size != 4:
                return False
            if isinstance(location, str):
                return operand.type == X86_OP_REG and insn.reg_name(operand.reg) == location
            return (operand.type == X86_OP_MEM and operand.mem.base == X86_REG_ESP and
                    not operand.mem.segment and not operand.mem.index and operand.mem.disp == location)

        targets = {}
        for site, location in stores:
            insn = reached.get(site)
            if insn is None or insn.mnemonic != "mov":
                return
            dest, source = insn.operands
            if not matches_location(insn, dest, location) or source.type != X86_OP_IMM:
                return
            target = source.imm & 0xFFFFFFFF
            section = self.image.section(target)
            if section is None or not section.executable or self.touches_data(target, target + 1):
                return
            targets[site] = target
        call_targets = {}
        for site, location, sources in calls:
            insn = reached.get(site)
            if insn is None or insn.mnemonic != "call" or not matches_location(insn, insn.operands[0], location):
                return
            if not sources or any(source not in targets for source in sources):
                return
            call_targets[site] = sorted({targets[source] for source in sources})
        for site, target in targets.items():
            self.add_entry(target, f"{kind}_callbacks", site)
        self.reviewed_call_targets[kind].update(call_targets)

    def add_vqa_frame_callback(self, insn):
        destination, value = insn.operands
        if destination.type != X86_OP_MEM or destination.size != 4 or value.type != X86_OP_IMM:
            return
        slot = destination.mem
        if (insn.reg_name(slot.base) == "esi" and not slot.index and not slot.segment and
                slot.disp in VQA_FRAME_CALLBACK_OFFSETS):
            self.add_entry(value.imm & 0xFFFFFFFF, "vqa_frame_callbacks", insn.address)

    def add_westwood_event_sink_methods(self, insn, proof):
        site, base, count, digest = proof
        if insn.address != site:
            return
        dest, source = insn.operands
        if (dest.type != X86_OP_MEM or dest.size != 4 or insn.reg_name(dest.mem.base) != "esi" or
                dest.mem.index or dest.mem.segment or dest.mem.disp or
                source.type != X86_OP_IMM or source.imm != base):
            return
        size = count * 4
        section = self.image.section(base, size)
        if section is None or section.executable or section.writable:
            return
        data = self.image.read(base, size)
        if hashlib.sha256(data).hexdigest() != digest:
            return
        methods = struct.unpack(f"<{count}I", data)
        for target in methods:
            target_section = self.image.section(target)
            if target_section is None or not target_section.executable or self.touches_data(target, target + 1):
                return
        for index, target in enumerate(methods):
            self.add_entry(target, "westwood_event_sink_methods", base + index * 4)

    def record_vqa_callback_installation(self, insn, kind, stores):
        proof = stores.get(insn.address)
        if proof is None:
            return
        register, displacement, offset, target = proof
        dest, source = insn.operands
        if (dest.type != X86_OP_MEM or dest.size != 4 or insn.reg_name(dest.mem.base) != register or
                dest.mem.index or dest.mem.segment or dest.mem.disp != displacement or
                source.type != X86_OP_IMM or source.imm != target):
            return
        if self.add_entry(target, kind, insn.address):
            self.vqa_callback_installations[kind][insn.address] = (offset, target)

    def record_vqa_playback_callbacks(self, start, call, reached):
        proof = VQA_PLAYBACK_CALLBACK_WINDOWS.get((start, call))
        if proof is None:
            return
        begin, end, digest, arguments = proof
        code = self.image.read(begin, end - begin)
        if code is None or hashlib.sha256(code).hexdigest() != digest:
            return
        kind = "vqa_playback_callbacks"
        for site, offset in arguments.items():
            push = reached.get(site)
            if push is not None and push.bytes[0] == 0x68:
                target = immediate(push)
                if self.add_entry(target, kind, site):
                    self.vqa_callback_installations[kind][site] = (offset, target)

    def add_verified_callback_stores(self, kind, start, end, digest, stores, reached):
        code = self.image.read(start, end - start)
        if code is None or hashlib.sha256(code).hexdigest() != digest:
            return
        for site, offset in stores:
            insn = reached.get(site)
            if insn is None or insn.mnemonic != "mov":
                continue
            dest, source = insn.operands
            if (dest.type == X86_OP_MEM and dest.size == 4 and dest.mem.base and not dest.mem.index and
                    not dest.mem.segment and dest.mem.disp == offset and source.type == X86_OP_IMM):
                self.add_entry(source.imm & 0xFFFFFFFF, kind, site)

    def record_spell_accept_callbacks(self, start, end, reached):
        if (start, end) != (SPELL_ACCEPT_START, SPELL_ACCEPT_END) or SPELL_ACCEPT_SWITCH not in self.switches:
            return
        destinations = self.sealed_tables.get(SPELL_ACCEPT_JUMP_TABLE, ())
        code = self.image.read(start, end - start)
        if len(destinations) != 78 or code is None or hashlib.sha256(code).hexdigest() != SPELL_ACCEPT_HASH:
            return
        for entry in destinations:
            load = reached.get(entry)
            if load is None or load.size != 5 or load.bytes[0] != 0xB8:
                continue
            following = entry + load.size
            if following != SPELL_ACCEPT_INSTANT_SETUP:
                jump = reached.get(following)
                if jump is None or jump.mnemonic != "jmp" or immediate(jump) != SPELL_ACCEPT_INSTANT_SETUP:
                    continue
            self.add_entry(load.operands[1].imm & 0xFFFFFFFF, "instant_spell_callbacks", entry)
        for site in SPELL_DURATION_CALLBACK_PUSHES:
            push = reached.get(site)
            if push is not None and push.bytes[0] == 0x68:
                self.add_entry(immediate(push), "duration_spell_callbacks", site)

    def vqa_installation_report(self, kind):
        return {
            address(site): {"offset": offset, "target": address(target)}
            for site, (offset, target) in sorted(self.vqa_callback_installations[kind].items())
        }

    def record_vqa_buffer_allocator_calls(self, start, end, reached, previous, branch_targets):
        proof = VQA_BUFFER_ALLOCATOR_ROUTINES.get(start)
        lifecycle = start in (VQA_DECODER_OPEN, 0x55AE50)
        if lifecycle:
            proof = VQA_MOVIE_DECODER_WINDOWS[start]
        if proof is None or end != proof[0]:
            return
        if hashlib.sha256(self.image.read(start, end - start)).hexdigest() != proof[1]:
            return
        for insn in reached.values():
            if insn.mnemonic != "call":
                continue
            if lifecycle:
                if insn.address not in VQA_MOVIE_BUFFER_LIFETIME_CALLS:
                    continue
            else:
                operand = insn.operands[0]
                if operand.type != X86_OP_MEM or operand.size != 4:
                    continue
                memory = operand.mem
                if (insn.reg_name(memory.base) != "esi" or memory.index or memory.segment or memory.disp != 0x44):
                    continue
                self.vqa_buffer_allocator_calls.add(insn.address)
            argument = immediate_callback_push(1, insn.address, previous, branch_targets, self.mapped_data,
                                               allow_imm8=True)
            if argument is None:
                argument = self.reviewed_callback_window_push(start, insn.address, 1, branch_targets, allow_imm8=True)
            if argument is not None:
                self.vqa_buffer_operation_arguments[insn.address] = (immediate(argument), argument.address)

    def add_cpp_throw_destructor(self, site, previous, branch_targets):
        push = immediate_callback_push(1, site, previous, branch_targets, self.mapped_data)
        if push is None and (start := CRT_THROW_DESCRIPTOR_PUSH.get(site)) is not None:
            # Both original throwers store the vtable in the local exception
            # object after pushing its address and immediately before throwing.
            offsets = (site, site - 7, site - 8)
            setup = tuple(previous.get(offset) for offset in offsets)
            if (tuple(insn.address if insn is not None else None for insn in setup) ==
                    (site - 7, site - 8, start) and not any(offset in branch_targets for offset in offsets)):
                code = self.image.read(start, 13)
                if code is not None and code[0] == 0x68 and code[5:9] == bytes.fromhex("50 C7 45 C4"):
                    push = setup[-1]
        if push is None:
            return
        info = immediate(push)
        section = self.image.section(info, 16)
        if section is None or section.executable or section.writable:
            return
        raw = self.image.read(info, 16)
        if raw is not None:
            _, destructor, _, _ = struct.unpack("<4I", raw)
            if destructor:
                self.add_entry(destructor, "cpp_exception_destructors", info + 4)

    def add_seh3_scope_callbacks(self, start, end):
        # The inline x86 prologue installs the scope table and _except_handler3
        # together in the current thread's exception registration chain.
        if end - start < 29:
            return ()
        prologue = self.image.read(start, 29)
        if (prologue[:6] != bytes.fromhex("55 8B EC 6A FF 68") or prologue[10] != 0x68 or
                prologue[15:] != bytes.fromhex("64 A1 00 00 00 00 50 64 89 25 00 00 00 00")):
            return ()
        table, handler = struct.unpack("<I", prologue[6:10])[0], struct.unpack("<I", prologue[11:15])[0]
        if handler != CRT_SEH3_HANDLER:
            return ()
        scopes = self.sealed_readonly_data.get(table)
        if not scopes:
            return ()
        callbacks = []
        for index, (enclosing, predicate, action) in enumerate(struct.iter_unpack("<iII", scopes)):
            if not -1 <= enclosing < index or not action:
                return ()
            if predicate:
                callbacks.append((predicate, "seh3_filters", table + 12 * index + 4))
            kind = "seh3_handlers" if predicate else "seh3_finalizers"
            callbacks.append((action, kind, table + 12 * index + 8))
        for target, _, _ in callbacks:
            section = self.image.section(target)
            if section is None or not section.executable or self.touches_data(target, target + 1):
                return ()
        self.add_entry(handler, "seh3_runtime_handlers", start + 10)
        for target, kind, site in callbacks:
            self.add_entry(target, kind, site)
        return tuple(target for target, _, _ in callbacks if start < target < end)

    def add_cpp_exception_callbacks(self, start, end):
        # PE32 MSVC registration of the per-function C++ frame handler.
        if end - start < 21:
            return
        prologue = self.image.read(start, min(end - start, 25))
        if prologue is None:
            return
        frame_chain = bytes.fromhex("64 A1 00 00 00 00 50 64 89 25 00 00 00 00")
        if (prologue[:6] == bytes.fromhex("55 8B EC 6A FF 68") and
                prologue[10:24] == frame_chain):
            operand_offset, registration = 6, start + 5
        elif prologue[:3] == bytes.fromhex("6A FF 68") and prologue[7:21] == frame_chain:
            operand_offset, registration = 3, start + 2
        elif (prologue[:9] == bytes.fromhex("64 A1 00 00 00 00 6A FF 68") and
              prologue[13:25] == bytes.fromhex("50 8B 44 24 10 64 89 25 00 00 00 00")):
            operand_offset, registration = 9, start + 8
        elif prologue[0] == 0xB8 and prologue[5] == 0xE8:
            displacement, = struct.unpack_from("<i", prologue, 6)
            if ((start + 10 + displacement) & 0xFFFFFFFF) != CRT_REGISTER_EXCEPTION_FRAME:
                return
            operand_offset, registration = 1, start
        else:
            return
        handler, = struct.unpack_from("<I", prologue, operand_offset)
        handler_section = self.image.section(handler, 10)
        if handler_section is None or not handler_section.executable or self.touches_data(handler, handler + 10):
            return
        stub = self.image.read(handler, 10)
        if stub is None or stub[0] != 0xB8 or stub[5] != 0xE9:
            return
        displacement, = struct.unpack_from("<i", stub, 6)
        if ((handler + 10 + displacement) & 0xFFFFFFFF) != CRT_CPP_FRAME_HANDLER:
            return

        def read_metadata(address, size):
            section = self.image.section(address, size)
            if section is not None and not section.executable and not section.writable:
                return self.image.read(address, size)
            return None

        descriptor, = struct.unpack_from("<I", stub, 1)
        info = read_metadata(descriptor, 32)
        if info is None:
            return
        magic, count, table, try_count, try_table = struct.unpack_from("<IiIiI", info)
        if magic != 0x19930520 or count < 0 or try_count < 0:
            return
        rows = ()
        if count:
            data = read_metadata(table, count * 8)
            if data is None:
                return
            rows = tuple(struct.iter_unpack("<iI", data))
            for state, (parent, callback) in enumerate(rows):
                if not -1 <= parent < state:
                    return
                if callback:
                    section = self.image.section(callback)
                    if section is None or not section.executable or self.touches_data(callback, callback + 1):
                        return
        catches = []
        if try_count:
            blocks = read_metadata(try_table, try_count * 20)
            if blocks is None:
                return
            for low, high, catch_high, handler_count, handlers in struct.iter_unpack("<iiiiI", blocks):
                if not 0 <= low <= high < catch_high < count or handler_count <= 0:
                    return
                entries = read_metadata(handlers, handler_count * 16)
                if entries is None:
                    return
                for index, (_, _, _, callback) in enumerate(struct.iter_unpack("<IIiI", entries)):
                    section = self.image.section(callback)
                    if section is None or not section.executable or self.touches_data(callback, callback + 1):
                        return
                    catches.append((callback, handlers + index * 16 + 12))

        self.add_entry(handler, "cpp_exception_handlers", registration)
        for state, (_, callback) in enumerate(rows):
            if callback:
                self.add_entry(callback, "cpp_unwind_callbacks", table + state * 8 + 4)

        for callback, site in catches:
            self.add_entry(callback, "cpp_catch_callbacks", site)
        return tuple(callback for callback, _ in catches)

    def walk(self, start, end):
        catch_entries = (*self.add_seh3_scope_callbacks(start, end), *(self.add_cpp_exception_callbacks(start, end) or ()))
        row_dispatches = {}
        if proof := VQA_INDEXED_ROW_DISPATCHES.get(start):
            verified_end, digest, dispatches = proof
            if end == verified_end and hashlib.sha256(self.image.read(start, end - start)).hexdigest() == digest:
                row_dispatches = dispatches

        def inside_code(va):
            return start <= va < end and not self.touches_data(va, va + 1)

        pending, reached, previous = [start, *catch_entries], {}, {}
        branch_targets = defaultdict(set, {target: {None} for target in catch_entries})
        local_jumps = {}
        fallthroughs = set()
        while pending:
            va = pending.pop()
            if va in reached or not inside_code(va):
                continue
            insn = self.instruction(va)
            if insn is None:
                continue
            following = va + insn.size
            if following > end or self.touches_data(va, following):
                continue
            reached[va] = insn
            self.decoded_instructions[va] = insn.size
            previous[following] = None if following in previous else insn
            if insn.group(CS_GRP_RET) or insn.mnemonic in ("int3", "ud2"):
                continue
            if insn.group(CS_GRP_CALL) and immediate(insn) == CRT_THROW_CPP_EXCEPTION:
                continue
            if insn.group(CS_GRP_JUMP):
                dest = immediate(insn)
                if dest is not None:
                    if inside_code(dest):
                        pending.append(dest)
                        branch_targets[dest].add(va)
                        if insn.mnemonic == "jmp":
                            local_jumps[va] = dest
                        else:
                            self.conditional_jumps[dest].add(va)
                    else:
                        section = self.image.section(dest)
                        if section is not None and section.executable and not self.touches_data(dest, dest + 1):
                            jumps = self.jumps if insn.mnemonic == "jmp" else self.conditional_jumps
                            jumps[dest].add(va)
                elif insn.mnemonic == "jmp":
                    destinations = switch_destinations(self.image, insn, previous, self.sealed_tables, inside_code)
                    if dispatch := row_dispatches.get(va):
                        base, stride = dispatch
                        rows = tuple(base - remainder * stride for remainder in range(32))
                        if all(inside_code(target) for target in rows):
                            destinations = rows
                    if destinations:
                        if self.switches.setdefault(va, destinations) != destinations:
                            raise ValueError(f"Conflicting switch destinations at {address(va)}")
                        pending.extend(destinations)
                        for target in destinations:
                            branch_targets[target].add(va)
                if insn.mnemonic == "jmp":
                    continue
            pending.append(following)
            fallthroughs.add(following)

        for site, dest in local_jumps.items():
            # A shorter overlapping range can make an internal join look
            # external. Require a decoded fallthrough from the longer range.
            if dest in fallthroughs and dest in reached:
                self.internal_jump_joins[dest].add(site)

        raster_proof = RASTER_CALLBACK_ROUTINES.get(start)
        if raster_proof is not None and end == raster_proof[0]:
            _, register, digest = raster_proof
            if hashlib.sha256(self.image.read(start, end - start)).hexdigest() == digest:
                slots = raster_register_calls(start, reached, register)
                self.raster_register_call_slots.update(slots)
                for sources in slots.values():
                    self.indirect_slots.update(sources)

        self.record_vqa_buffer_allocator_calls(start, end, reached, previous, branch_targets)
        self.record_reviewed_callback_calls(start, end, reached)
        self.record_spell_accept_callbacks(start, end, reached)
        if audio_installation := AUDIO_VOICE_CALLBACK_WINDOWS.get(start):
            self.add_verified_callback_stores("audio_voice_callbacks", start, *audio_installation, reached)
        if context_installation := AUDIO_CONTEXT_CALLBACK_WINDOWS.get(start):
            self.add_verified_callback_stores("audio_context_callbacks", start, *context_installation, reached)
        if particle_installation := PARTICLE_DEFAULT_CALLBACK_WINDOWS.get(start):
            self.add_verified_callback_stores("particle_default_callbacks", start, *particle_installation, reached)
        if window_installation := WINDOW_DEFAULT_CALLBACK_WINDOWS.get(start):
            self.add_verified_callback_stores("window_default_callbacks", start, *window_installation, reached)
        if stream_installation := CLIENT_STREAM_CALLBACK_STORES.get(start):
            self.add_verified_callback_stores("client_stream_callbacks", *stream_installation, reached)
        if ui_installation := UI_ANIMATION_CALLBACK_STORES.get(start):
            self.add_verified_callback_stores("ui_animation_callbacks", *ui_installation, reached)
        if fade_installation := SCREEN_FADE_DRAW_STORES.get(start):
            self.add_verified_callback_stores("screen_fade_draw_callbacks", start, *fade_installation, reached)
        if wall_installation := SAVED_WALL_CALLBACK_STORES.get(start):
            self.add_verified_callback_stores("restored_wall_spell_callbacks", *wall_installation, reached)
        vqa_installation = VQA_CALLBACK_INSTALLATIONS.get(start)
        westwood_event_table = WESTWOOD_EVENT_SINK_TABLES.get(start)
        if proof := VQA_CALLBACK_INSTALLATION_WINDOWS.get(start):
            first, call, limit, digest = proof
            window = self.image.read(first, limit - first)
            if (first not in reached or call not in reached or any(first < target <= call for target in branch_targets) or
                    window is None or hashlib.sha256(window).hexdigest() != digest):
                vqa_installation = None
        for va, insn in reached.items():
            self.record_reviewed_absolute_writes(insn)
            if insn.mnemonic == "mov":
                self.record_callback_store(insn, previous, branch_targets)
                self.record_update_callback_store(insn)
                self.add_msvc_vtable_callbacks(insn)
                self.add_manual_exception_frame_callback(insn, previous, branch_targets)
                if westwood_event_table is not None:
                    self.add_westwood_event_sink_methods(insn, westwood_event_table)
                if start == VQA_DECODER_SETUP:
                    self.add_vqa_frame_callback(insn)
                elif vqa_installation is not None:
                    self.record_vqa_callback_installation(insn, *vqa_installation)
            if insn.mnemonic == "jmp" and immediate(insn) is None and va not in self.switches:
                self.indirect_site(insn, previous, branch_targets)
            if not insn.group(CS_GRP_CALL):
                continue
            dest = immediate(insn)
            if dest is None:
                self.indirect_site(insn, previous, branch_targets)
                if (DIRECTDRAW_ATTACHED_SURFACE_ENUM_SITES.get(va) == start and
                        insn.bytes == b"\xff\x52\x24"):
                    self.add_callback_arguments("directdraw_surface_callbacks", (2,), va,
                                                previous, branch_targets)
                if registration := WIN32_CALLBACK_ARGUMENTS.get((start, va)):
                    slot, source, argument = registration
                    if absolute_memory_address(insn.operands[0]) == slot and self.is_import_slot(slot):
                        self.add_function_pointer_argument(start, va, source, argument, previous, branch_targets)
            elif insn.bytes[0] == 0xE8 and dest != va + insn.size:
                self.add_entry(dest, "direct_calls", va)
                if arguments := WINDOW_CALLBACK_ARGUMENTS.get(dest):
                    for index in arguments:
                        self.add_function_pointer_argument(start, va, "window_callbacks", index,
                                                           previous, branch_targets)
                if dest == MENU_SLIDE_ANIMATION and (animation := MENU_ANIMATION_CALLBACK_WINDOWS.get(va)):
                    limit, digest, sites = animation
                    self.add_verified_callback_stores("menu_animation_callbacks", va, limit, digest,
                                                      zip(sites, (0x30, 0x38)), reached)
                if dest == VQA_MOVIE_INITIALIZE:
                    self.add_callback_arguments("vqa_surface_callbacks", VQA_SURFACE_CALLBACK_ARGUMENTS,
                                                va, previous, branch_targets)
                if dest == VQA_SET_FRAME_CALLBACKS:
                    self.record_vqa_playback_callbacks(start, va, reached)
                if dest == CRT_THROW_CPP_EXCEPTION:
                    self.add_cpp_throw_destructor(va, previous, branch_targets)
                if dest == CRT_FUNCTION_RANGE:
                    self.add_crt_range_callbacks(va, previous, branch_targets)
                if dest == 0x449A10:
                    for index in (4, 5):
                        self.add_function_pointer_argument(start, va, "modal_dialog_callbacks", index,
                                                           previous, branch_targets)
                if pointer := FUNCTION_POINTER_ARGUMENTS.get(dest):
                    source, argument = pointer
                    game_loop = dest in GAME_LOOP_CALLBACKS
                    push = self.add_function_pointer_argument(start, va, source, argument, previous, branch_targets,
                                                             allow_imm8=game_loop)
                    if game_loop and push is not None:
                        self.game_loop_argument_pushes[va].add((push.address, immediate(push)))
                    if push is not None:
                        target = immediate(push)
                        if push.address in self.entries.get(target, {}).get(source, ()):
                            self.callback_argument_pushes[va].add((push.address, target))
        self.record_register_import_calls(start, end, reached, branch_targets)

    def report_renderer_callbacks(self):
        stores_by_slot = defaultdict(dict)
        for site, (slot, target, _) in self.callback_stores.items():
            if slot in REVIEWED_RENDERER_SLOT_STORES:
                stores_by_slot[slot][site] = target
        if self.matches_code_windows((INDEXED_SPRITE_BLEND_WINDOW,)):
            stores_by_slot[0x973F1C].update(
                (site, target) for site, target in INDEXED_SPRITE_BLEND_STORES.items()
                if site in self.decoded_instructions
            )

        installations, installed = {}, {}
        for slot, expected in sorted(REVIEWED_RENDERER_SLOT_STORES.items()):
            if stores_by_slot.get(slot) != expected:
                continue
            if selector := REVIEWED_RENDERER_SELECTOR_REFERENCES.get(slot):
                window, references = selector
                if (not self.matches_code_windows((window,)) or
                        not self.matches_absolute_global_references(slot, references)):
                    continue
            targets = set(expected.values())
            details = {}
            extra_writes = {0x47D5B9} if slot == SPRITE_PIXEL_READER_SLOT else set()
            writes = expected.keys() | extra_writes
            if slot in REVIEWED_RENDERER_WRITE_SLOTS and self.reviewed_absolute_writes[slot] != writes:
                continue
            if slot == SPRITE_PIXEL_READER_SLOT:
                if not self.matches_sprite_pixel_reader_swap():
                    continue
                targets.add(SPRITE_PIXEL_READER_OVERRIDE)
                details["temporary_reader"] = {
                    "install_call": address(SPRITE_PIXEL_READER_SWAP_CALL),
                    "target": address(SPRITE_PIXEL_READER_OVERRIDE),
                    "restore_call": address(SPRITE_PIXEL_READER_RESTORE_CALL),
                }
            if initial := RENDERER_INITIAL_TARGETS.get(slot):
                if self.image.read(slot, 4) != struct.pack("<I", initial):
                    continue
                details["initial_target"] = address(initial)
                targets.add(initial)
            if not all(self.instruction(target) is not None and not self.touches_data(target, target + 1)
                       for target in targets):
                continue
            for site, target in expected.items():
                self.add_entry(target, "renderer_slot_callbacks", site)
            installed[slot] = targets
            installations[address(slot)] = {
                **details,
                "stores": {address(site): address(target) for site, target in sorted(expected.items())},
                "installed_targets": [address(target) for target in sorted(targets)],
            }

        # The sealed sector/disc bodies prove the slot across the whole
        # control flow, including sites where a local backwards walk stops.
        observations = self.renderer_call_slot_observations | self.raster_register_call_slots
        calls = {}
        for site, slots in sorted(observations.items()):
            if not slots <= installed.keys():
                continue
            targets = set().union(*(installed[slot] for slot in slots))
            calls[address(site)] = {
                "slots": [address(slot) for slot in sorted(slots)],
                "installed_targets": [address(target) for target in sorted(targets)],
            }
        return installations, calls

    def matches_sprite_pixel_reader_swap(self):
        calls = {SPRITE_PIXEL_READER_SWAP_CALL, SPRITE_PIXEL_READER_RESTORE_CALL}
        return (
            self.entries.get(SPRITE_PIXEL_READER_SETTER) == {"direct_calls": calls}
            and self.matches_code_windows(SPRITE_PIXEL_READER_WINDOWS)
            and self.matches_absolute_global_references(SPRITE_PIXEL_READER_SLOT, SPRITE_PIXEL_READER_REFERENCES)
        )

    def report_movie_completion_dispatch(self):
        site = MOVIE_COMPLETION_DISPATCH
        slot = MOVIE_COMPLETION_SLOT
        if self.indirect.get(site) != "jmp":
            return {}
        branch = self.instruction(site)
        operand = branch.operands[0]
        if operand.size != 4 or absolute_memory_address(operand) != slot:
            return {}

        # The setter must copy exactly its first argument into the slot.
        setter = MOVIE_COMPLETION_SETTER
        body = b"\x8b\x44\x24\x04\xa3" + struct.pack("<I", slot) + b"\xc3"
        if (setter, setter + len(body)) not in self.code or self.image.read(setter, len(body)) != body:
            return {}
        callers = self.entries.get(setter, {}).get("direct_calls", set())
        # In the reviewed call sites the immediate push is the instruction
        # before the call. Keep the tail separate from the individual callback
        # entries if any decoded caller's argument could not be recovered.
        targets = {
            push + 5: target
            for target, proofs in self.entries.items()
            for push in proofs.get("movie_completion_callbacks", ())
        }
        if not callers or targets.keys() != callers:
            return {}
        return {address(site): {
            "slot": address(slot),
            "setter": address(setter),
            "installing_calls": {address(call): address(target) for call, target in sorted(targets.items())},
            "installed_targets": [address(target) for target in sorted(set(targets.values()))],
        }}

    def report_game_loop_callback_dispatches(self):
        idle = GAME_LOOP_IDLE_CALLBACK
        if self.image.read(idle, 6) != b"\xb8\x01\x00\x00\x00\xc3" or idle not in self.decoded_instructions:
            return {}
        startup_verified = self.matches_code_windows((GAME_LOOP_STARTUP_WINDOW,))
        dispatches = {}
        for setter, (source, slot, site) in GAME_LOOP_CALLBACKS.items():
            slot_bytes = struct.pack("<I", slot)
            default_write = b"\xc7\x05" + slot_bytes + struct.pack("<I", idle)
            body = b"\x8b\x44\x24\x04\x85\xc0\xa3" + slot_bytes + b"\x75\x0a" + default_write
            body += b"\xb8\x01\x00\x00\x00\xc3"
            exit_branch = b"\x85\xc0\x0f\x84" + struct.pack("<i", GAME_LOOP_CALLBACK_EXIT - (site + 14))
            if (self.indirect.get(site) != "call" or (setter, setter + len(body)) not in self.code or
                    self.image.read(setter, len(body)) != body or
                    self.image.read(site, 14) != b"\xff\x15" + slot_bytes + exit_branch or
                    not self.matches_absolute_global_references(slot, (setter + 7, setter + 15, site + 2))):
                continue

            references = self.entries.get(setter, {})
            callers = references.get("direct_calls", set())
            if not callers or references.keys() != {"direct_calls"}:
                continue
            registrations = {}
            for call in sorted(callers):
                observations = self.game_loop_argument_pushes[call]
                if len(observations) == 1:
                    push, supplied = next(iter(observations))
                elif not observations and startup_verified and call in GAME_LOOP_STARTUP_ZERO_PUSHES:
                    push, supplied = GAME_LOOP_STARTUP_ZERO_PUSHES[call], 0
                    if push + 1 != call or self.image.read(push, 1) != b"\x55":
                        continue
                else:
                    continue
                target = supplied or idle
                if target not in self.decoded_instructions:
                    continue
                registrations[address(call)] = {
                    "argument_push": address(push), "target": address(target), "uses_default": supplied == 0,
                }
            if len(registrations) != len(callers):
                continue
            dispatches[address(site)] = {
                "callback_kind": source, "slot": address(slot), "setter": address(setter),
                "default_target": address(idle), "exit_on_zero": address(GAME_LOOP_CALLBACK_EXIT),
                "installing_calls": registrations,
                "installed_targets": sorted({row["target"] for row in registrations.values()}),
            }
        return dispatches

    def record_reviewed_absolute_writes(self, insn):
        for operand in insn.operands:
            if operand.type != X86_OP_MEM or not operand.access & CS_AC_WRITE:
                continue
            memory = operand.mem
            if memory.base or memory.segment:
                continue
            start = memory.disp & 0xFFFFFFFF
            for slot, size in REVIEWED_ABSOLUTE_WRITE_SPANS:
                if start < slot + size and slot < start + operand.size:
                    self.reviewed_absolute_writes[slot].add(insn.address)

    def matches_code_windows(self, windows):
        for start, end, digest in windows:
            code = self.image.read(start, end - start)
            if code is None or hashlib.sha256(code).hexdigest() != digest:
                return False
        return True

    def matches_game_tail_windows(self, site):
        return self.indirect.get(site) == "jmp" and self.matches_code_windows(GAME_TAIL_PROOF_WINDOWS[site])

    def report_game_tail_dispatches(self):
        dispatches = {}
        site, slot = PLATFORM_CLOCK_TAIL, PLATFORM_CLOCK_SLOT
        if (self.matches_game_tail_windows(site) and
                self.image.read(site, 6) == b"\xff\x25" + struct.pack("<I", slot) and
                self.reviewed_absolute_writes[slot] == PLATFORM_CLOCK_INSTALLS.keys() and
                all(self.callback_stores.get(source, ())[:2] == (slot, target)
                    for source, target in PLATFORM_CLOCK_INSTALLS.items()) and
                all(target in self.decoded_instructions for target in PLATFORM_CLOCK_INSTALLS.values())):
            for source, target in PLATFORM_CLOCK_INSTALLS.items():
                self.add_entry(target, "platform_clock_callbacks", source)
            dispatches[address(site)] = {
                "slot": address(slot),
                "stores": {address(s): address(t) for s, t in PLATFORM_CLOCK_INSTALLS.items()},
                "targets": [address(t) for t in sorted(set(PLATFORM_CLOCK_INSTALLS.values()))],
            }

        site, slot, table = ADVANCED_SERVER_REFRESH_TAIL, ADVANCED_SERVER_TAB_SLOT, ADVANCED_SERVER_REFRESH_TABLE
        targets = ADVANCED_SERVER_REFRESH_TARGETS
        stores = ADVANCED_SERVER_TAB_STORES
        if (self.matches_game_tail_windows(site) and self.reviewed_absolute_writes[slot] == stores.keys() and
                not self.reviewed_absolute_writes[table] and
                all(not target or target in self.decoded_instructions for target in targets) and
                self.image.read(table, 4 * len(targets)) == struct.pack(f"<{len(targets)}I", *targets)):
            for index, target in enumerate(targets):
                if target:
                    self.add_entry(target, "advanced_server_refresh_callbacks", table + 4 * index)
            dispatches[address(site)] = {
                "selector_slot": address(slot),
                "selector_stores": {address(s): t for s, t in stores.items()},
                "table": address(table),
                "targets_by_tab": [address(t) if t else None for t in targets],
            }
        return dispatches

    def report_vqa_movie_surface_dispatches(self):
        setup = VQA_MOVIE_SURFACE_SETUP_CALL
        if self.entries.get(VQA_MOVIE_INITIALIZE) != {"direct_calls": {setup}}:
            return {}
        windows = ((start, end, digest) for start, (end, digest) in VQA_MOVIE_SURFACE_WINDOWS.items())
        if not self.matches_code_windows(windows):
            return {}
        pushed_targets = {
            push: target
            for target, references in self.entries.items()
            for push in references.get("vqa_surface_callbacks", ())
        }
        dispatches = {}
        for site, (kind, receiver, offset, argument) in VQA_MOVIE_SURFACE_BRANCHES.items():
            push = VQA_MOVIE_SURFACE_PUSHES[argument]
            target = pushed_targets.get(push)
            if self.indirect.get(site) != kind or target not in self.decoded_instructions:
                continue
            branch = self.instruction(site)
            operand = branch.operands[0]
            if operand.type != X86_OP_MEM or operand.size != 4:
                continue
            memory = operand.mem
            if memory.index or memory.segment or branch.reg_name(memory.base) != receiver or memory.disp != offset:
                continue
            dispatches[address(site)] = {
                "target": address(target), "field_offset": offset, "argument_index": argument,
                "installing_call": address(setup), "argument_push": address(push),
            }
        return dispatches

    def report_vqa_movie_buffer_dispatch(self):
        if any(self.entries.get(routine) != {"direct_calls": set(callers)}
               for routine, callers in VQA_MOVIE_BUFFER_CALLERS.items()):
            return {}
        windows = ((start, end, digest) for start, (end, digest) in VQA_MOVIE_BUFFER_WINDOWS.items())
        if not self.matches_code_windows(windows):
            return {}
        install = self.vqa_callback_installations["vqa_movie_callbacks"].get(VQA_MOVIE_BUFFER_INSTALL)
        if install is None:
            return {}
        offset, target = install
        if offset != 0x44 or target not in self.decoded_instructions:
            return {}
        call_sites = self.vqa_buffer_allocator_calls | VQA_MOVIE_BUFFER_LIFETIME_CALLS
        call_sites = sorted(site for site in call_sites if self.indirect.get(site) == "call")
        dispatch = {
            "target": address(target), "field_offset": offset,
            "installing_write": address(VQA_MOVIE_BUFFER_INSTALL),
            "calls": [address(site) for site in call_sites],
        }
        destinations = self.sealed_tables.get(VQA_MOVIE_BUFFER_TABLE, ())
        if (target == VQA_MOVIE_BUFFER_SELECTOR_WINDOW[0] and VQA_MOVIE_BUFFER_SWITCH in self.switches and
                len(destinations) == 5 and self.matches_code_windows((VQA_MOVIE_BUFFER_SELECTOR_WINDOW,))):
            operations = {}
            for site in call_sites:
                selector, push = self.vqa_buffer_operation_arguments.get(site, (0, 0))
                if 2 <= selector <= 6 and (handler := destinations[selector - 2]) in self.decoded_instructions:
                    operations[address(site)] = {
                        "selector": selector, "argument_push": address(push), "handler": address(handler),
                    }
            dispatch["operation_by_call"] = operations
        return dispatch

    def matches_absolute_global_references(self, slot, references):
        if any(self.image.read(site, 4) != struct.pack("<I", slot) for site in references):
            return False
        # Reject extra encoded references to the four bytes, including in
        # data sections where another routine could load an alias.
        sections = [self.image.data[section.offset:section.offset + section.size] for section in self.image.sections]
        patterns = [struct.pack("<I", option_byte) for option_byte in range(slot, slot + 4)]
        counts = tuple(sum(data.count(pattern) for data in sections) for pattern in patterns)
        return counts == (len(references), 0, 0, 0)

    def is_zero_filled_global_word(self, slot):
        return any(
            section.writable and section.start + section.size <= slot and
            slot + 4 <= section.start + section.mapped_size for section in self.image.sections
        )

    def matches_vqa_zero_filled_global(self, slot, references):
        return (not self.reviewed_absolute_writes[slot] and self.is_zero_filled_global_word(slot)
                and self.matches_absolute_global_references(slot, references))

    def matches_vqa_frame_stream_scope(self):
        if any(self.entries.get(routine) != {"direct_calls": set(callers)}
               for routine, callers in VQA_MOVIE_FRAME_STREAM_CALLERS.items()):
            return False
        windows = ((start, end, digest) for start, (end, digest) in VQA_MOVIE_FRAME_STREAM_WINDOWS.items())
        return self.matches_code_windows(windows) and self.matches_vqa_zero_filled_global(
            VQA_MOVIE_FRAME_CACHE_MODE, VQA_MOVIE_FRAME_CACHE_MODE_REFERENCES,
        )

    def report_vqa_movie_input_dispatches(self):
        if any(self.entries.get(routine) != {"direct_calls": set(callers)}
               for routine, callers in VQA_MOVIE_STREAM_CALLERS.items()):
            return {}, []
        windows = ((start, end, digest) for start, (end, digest) in VQA_MOVIE_STREAM_WINDOWS.items())
        if not self.matches_code_windows(windows) or not self.matches_vqa_zero_filled_global(
            VQA_PLAYBACK_OPTIONS, VQA_PLAYBACK_OPTIONS_REFERENCES,
        ):
            return {}, []
        install = self.vqa_callback_installations["vqa_movie_callbacks"].get(VQA_MOVIE_STREAM_INSTALL)
        if install is None or install[0] != 0x40 or install[1] not in self.decoded_instructions:
            return {}, []
        sites = set(VQA_MOVIE_STREAM_CALLS)
        cache_only = ()
        if self.matches_vqa_frame_stream_scope():
            sites.update(VQA_MOVIE_FRAME_STREAM_CALLS)
            cache_only = VQA_MOVIE_CACHE_ONLY_INPUT_CALLS
            sites.difference_update(cache_only)
        dispatches = {address(site): address(install[1]) for site in sorted(sites) if self.indirect.get(site) == "call"}
        return dispatches, [address(site) for site in cache_only if self.indirect.get(site) == "call"]

    def report_vqa_movie_audio_dispatches(self):
        if any(self.entries.get(routine) != {"direct_calls": set(callers)}
               for routine, callers in VQA_MOVIE_AUDIO_CALLERS.items()):
            return {}
        if any(self.entries.get(routine) != {kind: {site}}
               for routine, (kind, site) in VQA_MOVIE_AUDIO_CALLBACK_REFERENCES.items()):
            return {}
        windows = ((start, end, digest) for start, (end, digest) in VQA_MOVIE_AUDIO_WINDOWS.items())
        if not self.matches_code_windows(windows):
            return {}
        install = self.vqa_callback_installations["vqa_movie_callbacks"].get(VQA_MOVIE_AUDIO_INSTALL)
        if install is None or install[0] != 0x58 or install[1] not in self.decoded_instructions:
            return {}
        routes = dict.fromkeys(VQA_MOVIE_AUDIO_DEVICE_CALLS, install[1])
        descriptor = self.vqa_callback_installations["vqa_audio_buffer_callbacks"]
        for slot, (write, source, offset, calls) in VQA_MOVIE_AUDIO_DESCRIPTOR_SLOTS.items():
            argument = descriptor.get(source)
            if (self.reviewed_absolute_writes[slot] != {write} or argument is None or
                    argument[0] != offset or argument[1] not in self.decoded_instructions):
                return {}
            routes.update(dict.fromkeys(calls, argument[1]))
        return {address(site): address(target) for site, target in sorted(routes.items())
                if self.indirect.get(site) == "call"}

    def report_vqa_movie_output_dispatch(self):
        if any(self.entries.get(routine) != {"direct_calls": set(callers)}
               for routine, callers in VQA_MOVIE_OUTPUT_CALLERS.items()):
            return {}
        if any(self.entries.get(routine) != {kind: {site}}
               for routine, (kind, site) in VQA_MOVIE_OUTPUT_CALLBACK_REFERENCES.items()):
            return {}
        windows = ((start, end, digest) for start, (end, digest) in VQA_MOVIE_OUTPUT_WINDOWS.items())
        if not self.matches_code_windows(windows) or not self.matches_vqa_zero_filled_global(
            VQA_PLAYBACK_OPTIONS, VQA_PLAYBACK_OPTIONS_REFERENCES,
        ):
            return {}
        installed = self.vqa_callback_installations["vqa_movie_callbacks"]
        if any(installed.get(site) != proof for site, proof in VQA_MOVIE_OUTPUT_INSTALLATIONS.items()):
            return {}
        if (self.reviewed_absolute_writes[VQA_DEFAULT_SETTINGS] or
                not self.matches_code_windows((VQA_DEFAULT_SETTINGS_WINDOW,)) or
                not self.matches_absolute_global_references(VQA_DEFAULT_SETTINGS, (0x55A76C,)) or
                not self.matches_absolute_global_references(VQA_DEFAULT_SETTINGS + 0x14, ())):
            return {}
        routes = dict.fromkeys(VQA_MOVIE_DISPLAY_CALLS, installed[0x557E4A][1])
        routes.update({0x55B115: 0x560030, 0x55B222: 0x560030, 0x55B9EB: 0x5606D0})
        return {
            "fixed_calls": {address(site): address(target) for site, target in sorted(routes.items())
                            if self.indirect.get(site) == "call" and target in self.decoded_instructions},
            "runtime_targets": {address(site): [address(target) for target in targets]
                                for site, targets in VQA_MOVIE_OUTPUT_TARGET_CHOICES.items()
                                if self.indirect.get(site) == "call" and
                                all(target in self.decoded_instructions for target in targets)},
            "inactive_calls": [address(site) for site in VQA_MOVIE_INACTIVE_OUTPUT_CALLS
                               if self.indirect.get(site) == "call"],
        }

    def report_vqa_inactive_surface_callbacks(self):
        windows = ((start, end, digest) for start, (end, digest) in VQA_DIRECTDRAW_ERROR_WINDOWS.items())
        if not self.matches_code_windows(windows):
            return {}
        return {
            address(site): address(slot)
            for slot, (references, calls) in VQA_DIRECTDRAW_ERROR_CALLBACKS.items()
            if self.matches_vqa_zero_filled_global(slot, references)
            for site in calls if self.indirect.get(site) == "call"
        }

    def report_com_methods(self, windows, creation_thunks, method_calls):
        if not self.matches_code_windows(windows) or any(
            not self.is_import_slot(slot) or self.image.read(thunk, 6) != b"\xff\x25" + struct.pack("<I", slot)
            for thunk, slot in creation_thunks.items()
        ):
            return {}
        methods = {}
        for interface, offsets in method_calls.items():
            for offset, (method, sites) in offsets.items():
                for site in sites:
                    if self.calls_indirect_table_slot(site, offset):
                        methods[address(site)] = {"interface": interface, "method": method, "vtable_offset": offset}
        return dict(sorted(methods.items()))

    def calls_indirect_table_slot(self, site, offset):
        if self.indirect.get(site) != "call":
            return False
        operand = self.instruction(site).operands[0]
        return (operand.type == X86_OP_MEM and operand.mem.base != 0
                and is_base_relative_word(operand, operand.mem.base, offset))

    def report_audio_driver_methods(self):
        if not self.matches_code_windows(AUDIO_DRIVER_DISPATCH_WINDOWS):
            return {}
        methods = {}
        for table, sites in AUDIO_DRIVER_DISPATCHES.items():
            for site, (role, offset) in sites.items():
                if self.calls_indirect_table_slot(site, offset):
                    target, = struct.unpack("<I", self.image.read(table + offset, 4))
                    methods[address(site)] = {
                        "method": role, "table": address(table), "table_offset": offset, "stock_target": address(target),
                    }
        return dict(sorted(methods.items()))

    def report_audio_object_callbacks(self):
        if not self.matches_code_windows(AUDIO_OBJECT_CALLBACK_DISPATCH_WINDOWS):
            return {}
        callbacks = {}
        for site, (kind, offset, load, installation) in AUDIO_OBJECT_CALLBACK_DISPATCHES.items():
            if self.calls_object_field(site, offset, load_site=load):
                context = {"callback": kind, "object_offset": offset}
                if installation is not None:
                    store = self.instruction(installation)
                    context["stock_installation"] = address(installation)
                    context["stock_target"] = address(store.operands[1].imm & 0xFFFFFFFF)
                callbacks[address(site)] = context
        return callbacks

    def indirect_call_source(self, site, load_site):
        if self.indirect.get(site) != "call":
            return None
        operand = self.instruction(site).operands[0]
        if load_site is None:
            return operand
        # The caller also verifies the window between the target load and use.
        if operand.type != X86_OP_REG or load_site >= site or load_site not in self.decoded_instructions:
            return None
        load = self.instruction(load_site)
        if load.mnemonic == "mov":
            destination, source = load.operands
            if destination.type == X86_OP_REG and destination.reg == operand.reg:
                return source
        return None

    def pushed_register(self, site):
        if self.decoded_instructions.get(site) != 1:
            return None
        push = self.instruction(site)
        if push.mnemonic == "push" and push.operands[0].type == X86_OP_REG:
            return push.operands[0].reg
        return None

    def calls_object_field(self, site, offset, receiver_argument=0, load_site=None, *, receiver_push=None):
        operand = self.indirect_call_source(site, load_site)
        if operand is None:
            return False
        if receiver_push is None:
            receiver_push = site - receiver_argument - 1
            if any(self.pushed_register(push) is None for push in range(receiver_push + 1, site)):
                return False
        if receiver_push >= site:
            return False
        receiver = self.pushed_register(receiver_push)
        return receiver is not None and is_base_relative_word(operand, receiver, offset)

    def report_westwood_service_callbacks(self):
        callbacks = {}
        for window, sites in WESTWOOD_SERVICE_CALLBACKS.items():
            if not self.matches_code_windows((window,)):
                continue
            for site, slot, offset, role in sites:
                operand = self.indirect_call_source(site, None)
                if operand is not None and is_base_relative_word(operand, X86_REG_ESI, offset):
                    callbacks[address(site)] = {
                        "callback": role, "record_list_slot": address(slot), "callback_offset": offset,
                    }
        return dict(sorted(callbacks.items()))

    def report_game_stream_callbacks(self):
        if not self.matches_code_windows((GAME_STREAM_CALLBACK_SETUP,)):
            return {}
        callbacks = {}
        for window, sites in GAME_STREAM_CALLBACK_WINDOWS.items():
            if not self.matches_code_windows((window,)):
                continue
            for site, stream, offset, role in sites:
                operand = self.indirect_call_source(site, None)
                if operand is None or not is_base_relative_word(operand, stream, offset):
                    continue
                option, default, buffer, size = GAME_STREAM_CALLBACK_FIELDS[offset]
                callbacks[address(site)] = {
                    "callback": role, "stream_offset": offset, "options_offset": option,
                    "default_target": address(default),
                    "arguments": ["peer_slot", buffer, size, "context"],
                }
        return dict(sorted(callbacks.items()))

    def report_lobby_discovery_delivery(self):
        site, slot = 0x554EC5, 0x83A19C
        if not self.matches_code_windows((LOBBY_DISCOVERY_RECEIVE_WINDOW, LOBBY_DISCOVERY_CALLBACK_SETTER)):
            return {}
        operand = self.indirect_call_source(site, None)
        if operand is None or absolute_memory_address(operand) != slot:
            return {}
        targets = [
            address(target) for target, references in sorted(self.entries.items())
            if references.get("lobby_discovery_callbacks")
        ]
        if not targets:
            return {}
        return {address(site): {
            "callback": "deliver_lobby_discovery_listing", "slot": address(slot),
            "setter": address(LOBBY_DISCOVERY_CALLBACK_SETTER[0]), "registered_targets": targets,
            "arguments": ["host", "port", "listing_name", "datagram"],
        }}

    def report_instant_spell_dispatch(self):
        call = self.indirect_call_source(SPELL_ACCEPT_INSTANT_CALL, None)
        table = self.sealed_tables.get(SPELL_ACCEPT_JUMP_TABLE, ())
        if (call is None or call.type != X86_OP_REG or call.reg != X86_REG_EAX or
                not table or self.switches.get(SPELL_ACCEPT_SWITCH) != table or
                not self.matches_code_windows((SPELL_ACCEPT_SELECTOR_WINDOW,))):
            return {}
        start, end, _ = SPELL_ACCEPT_SELECTOR_WINDOW
        selector = self.image.read(start, end - start)
        if any(slot >= len(table) for slot in selector):
            return {}
        instant_cases = {
            case: target
            for target, references in self.entries.items()
            for case in references.get("instant_spell_callbacks", ())
        }
        spell_targets = {
            str(spell_id): {"case": address(table[slot]), "target": address(instant_cases[table[slot]])}
            for spell_id, slot in enumerate(selector, 1) if table[slot] in instant_cases
        }
        if not spell_targets:
            return {}
        return {address(SPELL_ACCEPT_INSTANT_CALL): {
            "callback": "apply_selected_instant_spell",
            "selector": address(start),
            "jump_table": address(SPELL_ACCEPT_JUMP_TABLE),
            "spell_targets": spell_targets,
        }}

    def report_duration_spell_dispatches(self):
        if not self.matches_code_windows((SPELL_DURATION_CREATE_WINDOW,)):
            return {}
        dispatches = {}
        for window, (site, load, offset, installation, argument, role) in SPELL_DURATION_RECORD_CALLBACKS.items():
            if self.matches_code_windows((window,)) and self.calls_object_field(site, offset, load_site=load):
                dispatches[address(site)] = {
                    "callback": role, "record_offset": offset, "callback_load": address(load),
                    "installation": address(installation), "constructor_argument": argument,
                }
        return dict(sorted(dispatches.items()))

    def report_modifier_parser_dispatches(self):
        dispatches = {}
        for site, (table_load, callback_load, window) in MODIFIER_PARSER_DISPATCHES.items():
            if not self.matches_code_windows((window,)) or table_load not in self.decoded_instructions:
                continue
            table_move = self.instruction(table_load)
            if table_move.mnemonic != "mov":
                continue
            row_register, source = table_move.operands
            if row_register.type != X86_OP_REG or source.type != X86_OP_IMM:
                continue
            stride, offset = (8, 4) if callback_load is None else (12, 8)
            operand = self.indirect_call_source(site, callback_load)
            if operand is None or not is_base_relative_word(operand, row_register.reg, offset):
                continue
            table = source.imm & 0xFFFFFFFF
            info = self.indexed_callback_fields.get(table + offset)
            if info is None or info[:2] != (table, stride):
                continue
            parsers = {}
            for index in range(info[2]):
                row = table + stride * index
                name_pointer, = struct.unpack("<I", self.image.read(row, 4))
                target, = struct.unpack("<I", self.image.read(row + offset, 4))
                name = original_ascii_name(self.image, name_pointer)
                if name is None or name in parsers:
                    break
                parsers[name] = address(target) if target else None
            else:
                dispatches[address(site)] = {
                    "table": address(table), "table_load": address(table_load), "row_size": stride,
                    "parser_offset": offset, "stock_parsers": parsers,
                }
        return dispatches

    def modifier_effect_guard(self, site, field):
        load, compare, target, windows = MODIFIER_EFFECT_TARGET_GUARDS[site]
        if not self.matches_code_windows(windows) or not all(
            point in self.decoded_instructions for point in (load, compare)
        ):
            return None
        move, test = self.instruction(load), self.instruction(compare)
        if move.mnemonic != "mov" or test.mnemonic != "cmp":
            return None
        register, source = move.operands
        tested, expected = test.operands
        receiver = self.instruction(site - 1).operands[0]
        if (register.type != X86_OP_REG or tested.type != X86_OP_REG or tested.reg != register.reg
                or expected.type != X86_OP_IMM or expected.imm != target
                or not is_base_relative_word(source, receiver.reg, field)):
            return None
        guard = self.instruction(compare + test.size)
        if guard is not None and guard.mnemonic == "jne":
            skip = immediate(guard)
            if skip is not None and skip > site:
                return target
        return None

    def report_modifier_effect_dispatches(self):
        dispatches = {}
        for site, (effect, field, load, receiver_push, window) in MODIFIER_EFFECT_DISPATCHES.items():
            if not self.matches_code_windows((window,)) or not self.calls_object_field(
                site, field, load_site=load, receiver_push=receiver_push
            ):
                continue
            context = {
                "effect": effect, "effect_field_offset": field, "registration_table": address(MODIFIER_EFFECT_TABLES[field]),
            }
            if site in MODIFIER_EFFECT_TARGET_GUARDS:
                target = self.modifier_effect_guard(site, field)
                if target is not None:
                    context["fixed_target"] = address(target)
            dispatches[address(site)] = context
        return dispatches

    def report_windows_ime_dispatches(self):
        base_field = 0x50
        if (not self.matches_code_windows((WINDOWS_IME_PROCEDURE_INSTALLATION,))
                or 0x573756 not in self.entries.get(WINDOWS_IME_SUBCLASS, {}).get("native_window_procedure_callbacks", ())):
            return {}
        dispatches = {}
        for window, (site, register, role, converted_text) in WINDOWS_IME_PROCEDURE_DISPATCHES.items():
            source = self.indirect_call_source(site, None)
            if (source is None or not is_base_relative_word(source, register, base_field)
                    or not self.matches_code_windows((window,))):
                continue
            dispatches[address(site)] = {
                "callback": role, "previous_procedure_offset": base_field,
                "subclass_registration_call": address(0x573761), "installing_write": address(0x573771),
                "arguments": ["window", "message", "wparam", "lparam"],
            }
            if converted_text:
                dispatches[address(site)]["message"] = "0x0410"
        return dict(sorted(dispatches.items()))

    def report_window_procedure_dispatches(self):
        return {
            address(site): {"procedure": kind, "window_field_offset": offset, "wrapper": address(window[0])}
            for site, (kind, offset, window) in WINDOW_PROCEDURE_DISPATCHES.items()
            if self.matches_code_windows((window,)) and self.calls_object_field(site, offset)
        }

    def options_audio_checkbox_caches(self, registrations):
        caches = {}
        for start in registrations:
            key, lookup, store = (self.instruction(start + offset) for offset in (0, 6, 14))
            if any(insn is None or insn.address not in self.decoded_instructions for insn in (key, lookup, store)):
                continue
            control = immediate(key)
            if (key.mnemonic != "push" or control not in (361, 362, 363) or
                    lookup.mnemonic != "call" or immediate(lookup) != 0x46B0C0 or store.mnemonic != "mov"):
                continue
            dest, source = store.operands
            slot = absolute_memory_address(dest)
            if slot is not None and dest.size == 4 and source.type == X86_OP_REG and source.reg == X86_REG_EAX:
                caches[slot] = (control, lookup.address, store.address)
        return caches

    def report_options_audio_checkbox_dispatches(self):
        dispatches = {}
        for screen, (initializer, handler, file_push, registrations) in OPTIONS_AUDIO_CHECKBOX_SCREENS.items():
            if not self.matches_code_windows((initializer, handler)):
                continue
            proc, file, load = (self.instruction(file_push + offset) for offset in (-5, 0, 5))
            if (proc is None or file is None or load is None or proc.mnemonic != "push" or file.mnemonic != "push" or
                    load.mnemonic != "call" or immediate(load) != 0x4A0AD0 or immediate(proc) != handler[0]):
                continue
            resource = original_ascii_name(self.image, immediate(file))
            if resource is None or resource.lower() != "options.wnd":
                continue
            caches = self.options_audio_checkbox_caches(registrations)
            for site, kind in sorted(self.indirect.items()):
                if (kind != "call" or not handler[0] <= site < handler[1] or
                        self.image.read(site - 7, 9) != b"\x6a\x02\x6a\x1c\x6a\x15\x51\xff\xd0"):
                    continue
                for length in (2, 6):
                    branch = site - 7 - length
                    if (self.decoded_instructions.get(branch) != length or
                            self.image.read(branch - 2, 2) != b"\x85\xc0"):
                        continue
                    jump = self.instruction(branch)
                    target = immediate(jump)
                    if jump.mnemonic != "je" or target is None or target < site + 2:
                        continue
                    field_load = branch - 8
                    if not self.calls_object_field(site, 0x174, load_site=field_load):
                        continue
                    reload = self.instruction(field_load - 6)
                    if reload is None or reload.mnemonic != "mov" or reload.size != 6:
                        continue
                    dest, source = reload.operands
                    slot = absolute_memory_address(source)
                    if dest.type != X86_OP_REG or dest.reg != X86_REG_ECX or slot not in caches:
                        continue
                    control, lookup, store = caches[slot]
                    dispatches[address(site)] = {
                        "screen": screen, "resource": resource, "control_id": control, "window_slot": address(slot),
                        "child_lookup": address(lookup), "slot_store": address(store), "window_field_offset": 0x174,
                        "key_event": {"event": 0x15, "key": 0x1C, "press": 2},
                    }
                    break
        return dict(sorted(dispatches.items()))

    def stack_word_load_register(self, site, offset):
        if site not in self.decoded_instructions:
            return None
        insn = self.instruction(site)
        if insn.mnemonic == "mov":
            dest, source = insn.operands
            if dest.type == X86_OP_REG and is_base_relative_word(source, X86_REG_ESP, offset):
                return dest.reg
        return None

    def report_menu_animation_dispatches(self):
        phases = {0x30: "slide_out_start", 0x34: "after_slide_out", 0x38: "slide_out_done", 0x3C: "slide_in_done"}
        dispatches = {}
        for site, (window, field, load, source) in MENU_ANIMATION_DISPATCH_PROOFS.items():
            if self.indirect.get(site) != "call" or not self.matches_code_windows((window,)):
                continue
            target = self.instruction(site).operands[0]
            if load is None:
                if source not in self.decoded_instructions or not is_base_relative_word(target, X86_REG_ESI, field):
                    continue
                lookup = self.instruction(source)
                if (lookup.mnemonic != "call" or immediate(lookup) != 0x43C520 or
                        self.image.read(source + lookup.size, 2) != b"\x8b\xf0"):
                    continue
                origin = {"animation_lookup": address(source)}
            else:
                # Cleanup reads a saved animation from EAX. The tick reads the
                # linked animation in ESI, initially loaded from the list head.
                animation_load = window[0] if field == 0x34 else window[0] + 4
                base = X86_REG_EAX if field == 0x34 else X86_REG_ESI
                if target.type != X86_OP_REG or any(addr not in self.decoded_instructions for addr in (load, animation_load)):
                    continue
                animation, proc = self.instruction(animation_load), self.instruction(load)
                if animation.mnemonic != "mov" or proc.mnemonic != "mov":
                    continue
                register, slot = animation.operands
                callback, member = proc.operands
                if (register.type != X86_OP_REG or register.reg != base or absolute_memory_address(slot) != source or
                        callback.type != X86_OP_REG or callback.reg != target.reg or not is_base_relative_word(member, base, field)):
                    continue
                origin = {"animation_slot": address(source), "callback_load": address(load)}
            dispatches[address(site)] = {
                "phase": phases[field], "routine": address(window[0]), "animation_field_offset": field, **origin,
            }
        return dict(sorted(dispatches.items()))

    def report_window_and_dialog_callbacks(self):
        callbacks = {}
        for site, (role, slot, load, window) in DIALOG_CALLBACK_DISPATCHES.items():
            if (self.indirect.get(site) != "call" or load not in self.decoded_instructions
                    or not self.matches_code_windows((window,))):
                continue
            operand = self.instruction(site).operands[0]
            insn = self.instruction(load)
            if insn.mnemonic != "mov" or operand.type != X86_OP_REG:
                continue
            register, source = insn.operands
            if (register.type == X86_OP_REG and register.reg == operand.reg and source.size == 4
                    and absolute_memory_address(source) == slot):
                callbacks[address(site)] = {"callback": role, "callback_slot": address(slot)}

        for site, (role, field, load, window) in WINDOW_DISPLAY_AND_CREATION_DISPATCHES.items():
            if self.matches_code_windows((window,)) and self.calls_object_field(site, field, load_site=load):
                callbacks[address(site)] = {"callback": role, "window_field_offset": field}

        if self.matches_code_windows((ITEM_AMOUNT_PREVIEW_DRAW_WINDOW,)) and self.calls_indirect_table_slot(0x4C00BC, 0x12C):
            callbacks[address(0x4C00BC)] = {
                "callback": "item_amount_preview_draw", "drawable_slot": address(0x7166EC), "drawable_field_offset": 0x12C,
            }

        if self.matches_code_windows(WINDOW_PROPERTY_DISPATCH_WINDOWS) and self.calls_indirect_table_slot(0x4A0F38, 4):
            start, end, _ = WINDOW_PROPERTY_PARSER_TABLE
            rows = struct.iter_unpack("<II", self.image.read(start, end - start))
            callbacks[address(0x4A0F38)] = {
                "callback": "parse_window_property", "table": address(start), "row_size": 8,
                "stock_targets": [address(target) for _, target in rows if target],
            }
        return dict(sorted(callbacks.items()))

    def visitor_call_operand(self, site):
        if self.indirect.get(site) != "call":
            return None
        for push_site in (site - 2, site - 1):
            if self.decoded_instructions.get(push_site) != 1 or self.instruction(push_site).mnemonic != "push":
                return None
        call = self.instruction(site)
        cleanup = site + call.size
        if self.image.read(cleanup, 3) == b"\x8b\x76\x04":  # Reload the live map node link at 00517BF7.
            cleanup += 3
        if self.image.read(cleanup, 3) != b"\x83\xc4\x08":  # Caller discards two arguments.
            return None
        return call.operands[0]

    def report_visitor_dispatches(self):
        dispatches = {}
        for start, (end, digest, argument, sites) in VISITOR_ARGUMENT_DISPATCHES.items():
            if not self.matches_code_windows(((start, end, digest),)):
                continue
            for site, load, stack_depth, visitor in sites:
                target = self.visitor_call_operand(site)
                register = self.stack_word_load_register(load, stack_depth + 4 * (argument + 1))
                if target is not None and target.type == X86_OP_REG and target.reg == register:
                    dispatches[address(site)] = {
                        "visitor": visitor, "iterator": address(start), "callback_argument": argument,
                        "callback_load": address(load),
                    }

        for site, (visitor, helper, wrapper, load, store, push, context_load, context_stack_offset) in VISITOR_CONTEXT_DISPATCHES.items():
            if (not self.matches_code_windows((helper, wrapper)) or
                    push not in self.entries.get(helper[0], {}).get("spatial_callbacks", ()) or
                    store not in self.decoded_instructions):
                continue
            # Both wrappers allocate 0x20 bytes before loading argument 2
            # and storing it at +8 in the stack context passed to the helper.
            context_field = 8
            argument = 2
            stored_register = self.stack_word_load_register(load, 0x20 + 4 * (argument + 1))
            save = self.instruction(store)
            if save.mnemonic != "mov":
                continue
            dest, source = save.operands
            if (not is_base_relative_word(dest, X86_REG_ESP, context_field) or
                    source.type != X86_OP_REG or source.reg != stored_register):
                continue
            target = self.visitor_call_operand(site)
            context_register = self.stack_word_load_register(context_load, context_stack_offset)
            if target is not None and is_base_relative_word(target, context_register, context_field):
                dispatches[address(site)] = {
                    "visitor": visitor, "iterator": address(wrapper[0]), "callback_argument": argument,
                    "callback_load": address(load), "filter": address(helper[0]),
                    "context_store": address(store), "context_field_offset": context_field,
                }
        return dict(sorted(dispatches.items()))

    def report_visitor_callers(self, dispatches):
        iterators = {
            int(row["iterator"], 16): row["callback_argument"] for row in dispatches.values()
        }
        forwarding = []
        # Group recursion passes the saved third argument in EBP.
        if 0x502670 in iterators:
            forwarding.append((0x502670, 0x502670, 0x50276A, 0x502767))
        # Both rectangle calls use the same second argument saved in EDI.
        if self.matches_code_windows((VISITOR_RECTANGLE_FORWARD_WINDOW,)):
            iterators[0x517ED0] = 1
            forwarding.extend((
                (0x517ED0, 0x517C10, 0x517EE2, 0x517EE0),
                (0x517ED0, 0x517DC0, 0x517EEA, 0x517EE8),
            ))

        callers = self.report_direct_callback_callers(iterators, "iterator", "callback_argument")
        for parent, child, site, push in forwarding:
            row = callers.get(address(site))
            if (row is not None and row["iterator"] == address(child) and not row["origins"] and
                    self.decoded_instructions.get(push) == 1):
                row["forwarded_from"] = {"iterator": address(parent), "push": address(push)}
        return callers

    def report_object_damage_dispatches(self):
        if not self.matches_code_windows(OBJECT_DAMAGE_REGISTRATION_WINDOWS):
            return {}
        damage = [site for site in OBJECT_DAMAGE_FIELD_CALL_SITES if self.calls_object_field(site, 0x2CC)]
        if self.matches_code_windows(ENERGY_BOLT_DAMAGE_WINDOWS):
            damage.extend(site for site in (0x52E934, 0x52EB4B) if self.indirect.get(site) == "call")
        sound = []
        if self.matches_code_windows((DAMAGE_SOUND_DISPATCH_WINDOW,)):
            sound = [site for site in (0x4E1049, 0x4E104F) if self.indirect.get(site) == "call"]

        report = {}
        for kind, calls in (("damage", damage), ("damage_sound", sound)):
            offset, arguments, table, rows, default = OBJECT_DAMAGE_REGISTRATIONS[kind]
            if self.indexed_callback_fields.get(table + 4) != (table, 8, rows):
                continue
            raw = self.image.read(table, rows * 8)
            report[kind] = {
                "object_field_offset": offset,
                "arguments": list(arguments),
                "registration_table": address(table),
                "default_target": address(default),
                "registered_targets": [address(target) for _, target in struct.iter_unpack("<II", raw)],
                "calls": [address(site) for site in sorted(calls)],
            }
        return report

    def report_object_collision_death_dispatches(self):
        report = {}
        for kind, (offset, arguments, table, rows, parser_call, windows) in OBJECT_COLLISION_DEATH_REGISTRATIONS.items():
            if (not self.matches_code_windows(windows) or
                    any(self.indexed_callback_fields.get(table + field) != (table, 16, rows) for field in (4, 12))):
                continue
            registry = list(struct.iter_unpack("<IIII", self.image.read(table, rows * 16)))
            calls = [site for site, window in OBJECT_COLLISION_DEATH_REGISTER_CALLS[kind].items()
                     if self.indirect.get(site) == "call" and self.matches_code_windows((window,))]
            if kind == "collision":
                calls.extend(site for site in OBJECT_COLLISION_FIELD_CALL_SITES if self.calls_object_field(site, offset))
            entry = {
                "object_field_offset": offset,
                "arguments": list(arguments),
                "registration_table": address(table),
                "registered_targets": sorted({address(target) for _, target, _, _ in registry if target}),
                "parameter_parsers": sorted({address(parser) for _, _, _, parser in registry if parser}),
                "calls": [address(site) for site in sorted(calls)],
            }
            if self.indirect.get(parser_call) == "call":
                entry["parameter_parser_call"] = address(parser_call)
            report[kind] = entry
        return report

    def report_object_transfer_dispatches(self):
        offset = 0x2C0
        table, rows, windows = OBJECT_TRANSFER_REGISTRATION
        if (self.indexed_callback_fields.get(table + 4) != (table, 8, rows) or
                not self.matches_code_windows(windows)):
            return {}
        contexts = {
            site: "null" for site in OBJECT_TRANSFER_NULL_PUSH_CALLS
            if self.calls_object_field(site, offset) and self.decoded_instructions.get(site - 3) == 2
            and self.image.read(site - 3, 2) == b"\x6a\x00"
        }
        contexts.update({
            site: context for site, (context, window) in OBJECT_TRANSFER_CONTEXT_WINDOWS.items()
            if self.calls_object_field(site, offset) and self.matches_code_windows((window,))
        })
        registry = self.image.read(table, rows * 8)
        return {
            "object_field_offset": offset,
            "arguments": ["object", "context"],
            "registration_table": address(table),
            "registered_targets": sorted({address(target) for _, target in struct.iter_unpack("<II", registry) if target}),
            "context_by_call": {address(site): context for site, context in sorted(contexts.items())},
        }

    def report_object_use_dispatches(self):
        offset = 0x2DC
        table, rows, parser_call, windows = OBJECT_USE_REGISTRATION
        if (not self.matches_code_windows(windows) or
                any(self.indexed_callback_fields.get(table + field) != (table, 16, rows) for field in (4, 12))):
            return {}
        registry = list(struct.iter_unpack("<IIII", self.image.read(table, rows * 16)))
        report = {
            "object_field_offset": offset,
            "arguments": ["owner", "item"],
            "registration_table": address(table),
            "registered_targets": sorted({address(target) for _, target, _, _ in registry if target}),
            "parameter_parsers": sorted({address(parser) for _, _, _, parser in registry if parser}),
            "context_by_call": {
                address(site): context for site, (context, window) in sorted(OBJECT_USE_DISPATCH_WINDOWS.items())
                if self.calls_object_field(site, offset, receiver_argument=1) and self.matches_code_windows((window,))
            },
        }
        if self.indirect.get(parser_call) == "call":
            report["parameter_parser_call"] = address(parser_call)
        return report

    def report_object_pickup_drop_dispatches(self):
        report = {}
        for kind, (offset, args, table, rows, parser_call, windows) in OBJECT_PICKUP_DROP_REGISTRATIONS.items():
            if (not self.matches_code_windows(windows) or
                    any(self.indexed_callback_fields.get(table + field) != (table, 12, rows) for field in (4, 8))):
                continue
            registry = list(struct.iter_unpack("<III", self.image.read(table, rows * 12)))
            entry = {
                "object_field_offset": offset,
                "arguments": list(args),
                "registration_table": address(table),
                "registered_targets": sorted({address(target) for _, target, _ in registry if target}),
                "parameter_parsers": sorted({address(parser) for _, _, parser in registry if parser}),
                "context_by_call": {
                    address(site): context for site, (context, load, window) in sorted(OBJECT_PICKUP_DROP_DISPATCH_WINDOWS[kind].items())
                    if self.matches_code_windows((window,)) and self.calls_object_field(site, offset, 1, load_site=load)
                },
            }
            if self.indirect.get(parser_call) == "call":
                entry["parameter_parser_call"] = address(parser_call)
            report[kind] = entry
        return report

    def report_object_creation_dispatches(self):
        report = {}
        for kind, (site, table, stride, rows, arguments, windows) in OBJECT_CREATION_DISPATCHES.items():
            if (self.indirect.get(site) != "call" or
                    self.indexed_callback_fields.get(table + 4) != (table, stride, rows) or
                    not self.matches_code_windows(windows)):
                continue
            registry = self.image.read(table, rows * stride)
            targets = {
                target for offset in range(4, len(registry), stride)
                if (target := struct.unpack_from("<I", registry, offset)[0])
            }
            report[kind] = {
                "call": address(site), "arguments": list(arguments), "registration_table": address(table),
                "registered_targets": [address(target) for target in sorted(targets)],
            }
        return report

    def report_object_init_update_dispatches(self):
        report = {}
        for kind, (offset, table, rows, parser_call, windows) in OBJECT_INIT_UPDATE_REGISTRATIONS.items():
            if (not self.matches_code_windows(windows) or
                    any(self.indexed_callback_fields.get(table + field) != (table, 16, rows) for field in (4, 12))):
                continue
            registry = list(struct.iter_unpack("<IIII", self.image.read(table, rows * 16)))
            contexts = {
                site: context for site, (context, load, window) in OBJECT_INIT_UPDATE_DISPATCH_WINDOWS[kind].items()
                if self.matches_code_windows((window,)) and self.calls_object_field(site, offset, load_site=load)
            }
            if kind == "init":
                join_call, join_window = OBJECT_JOIN_INIT_CALL
                if self.indirect.get(join_call) == "call" and self.matches_code_windows((join_window,)):
                    contexts[join_call] = "joining_player"
            entry = {
                "object_field_offset": offset,
                "arguments": ["object", "zero"] if kind == "init" else ["object"],
                "registration_table": address(table),
                "registered_targets": sorted({address(target) for _, target, _, _ in registry if target}),
                "parameter_parsers": sorted({address(parser) for _, _, _, parser in registry if parser}),
                "reachable_parameter_parsers": sorted({address(parser) for _, _, size, parser in registry if size and parser}),
                "context_by_call": {address(site): context for site, context in sorted(contexts.items())},
            }
            if self.indirect.get(parser_call) == "call":
                entry["parameter_parser_call"] = address(parser_call)
            report[kind] = entry
        return report

    def report_monster_action_dispatches(self):
        table, stride, rows = MONSTER_ACTION_TABLE
        dispatches = {}
        for site, (phase, field, window) in MONSTER_ACTION_DISPATCHES.items():
            proof = {"table": address(table), "slots": rows, "stride": stride, "field_offset": field}
            if self.indexed_callback_calls.get(site) != proof or not self.matches_code_windows((window,)):
                continue
            registry = self.image.read(table, rows * stride)
            targets_by_action = {}
            for action in range(rows):
                target, = struct.unpack_from("<I", registry, action * stride + field)
                if target:
                    targets_by_action[str(action)] = address(target)
            dispatches[address(site)] = {
                **proof, "phase": phase, "arguments": ["monster"], "targets_by_action": targets_by_action,
            }
        return dispatches

    def report_monster_definition_dispatches(self):
        dispatches = {}
        for window, (site, load, definition, update_reg, definition_reg, offset, role) in MONSTER_DEFINITION_CALLBACK_WINDOWS.items():
            if not self.matches_code_windows((window,)):
                continue
            target = self.indirect_call_source(site, load)
            if (target is None or not is_base_relative_word(target, definition_reg, offset) or
                    self.pushed_register(site - 1) != X86_REG_ESI or definition not in self.decoded_instructions):
                continue
            load_definition = self.instruction(definition)
            if load_definition.mnemonic != "mov":
                continue
            destination, source = load_definition.operands
            if (destination.type != X86_OP_REG or destination.reg != definition_reg or
                    not is_base_relative_word(source, update_reg, 0x1E4)):
                continue
            dispatches[address(site)] = {
                "callback": role, "arguments": ["monster"], "update_data_offset": 0x2EC,
                "definition_offset": 0x1E4, "definition_load": address(definition),
                "callback_offset": offset, "callback_load": address(load),
            }
        return dict(sorted(dispatches.items()))

    def report_radial_push_dispatch(self):
        site, load = 0x52E1C8, 0x52E1B0
        if not self.matches_code_windows(RADIAL_PUSH_CALLBACK_WINDOWS):
            return {}
        target = self.indirect_call_source(site, load)
        if (target is None or not is_base_relative_word(target, X86_REG_EDI, 0x14) or
                self.pushed_register(site - 1) != X86_REG_ESI):
            return {}
        return {address(site): {
            "callback": "before_applying_radial_force", "arguments": ["object", "distance", "context"],
            "initializer": address(RADIAL_PUSH_CALLBACK_WINDOWS[0][0]),
            "callback_offset": 0x14, "context_offset": 0x18, "callback_argument": 5, "context_argument": 6,
        }}

    def report_client_thing_draw_registrations(self):
        if (self.indirect.get(CLIENT_THING_DRAW_PARSER) != "call" or
                not self.matches_code_windows(CLIENT_THING_DRAW_WINDOWS)):
            return {}
        start, end, _ = CLIENT_THING_DRAW_WINDOWS[1]
        registry = {}
        rows = struct.iter_unpack("<IIII", self.image.read(start, end - start))
        for index, (name_pointer, target, kind, parser) in enumerate(rows):
            if not name_pointer:
                break
            name = original_ascii_name(self.image, name_pointer)
            if name is None or name in registry:
                return {}
            registry[name] = {
                "record": address(start + index * 16), "data_kind": kind,
                "draw": address(target) if target else None, "parse": address(parser) if parser else None,
            }
        return {"table": address(start), "parser_call": address(CLIENT_THING_DRAW_PARSER), "registrations": registry}

    def report_drawable_render_dispatches(self):
        draw_field = 0x12C

        def context(role, push):
            return {
                "render": role, "drawable_field_offset": draw_field, "drawable_push": address(push),
                "arguments": ["viewport", "drawable"],
            }

        dispatches = {}
        for window, sites in DRAWABLE_RENDER_WINDOWS.items():
            if not self.matches_code_windows((window,)):
                continue
            for site, push, role in sites:
                if self.calls_object_field(site, draw_field, receiver_push=push):
                    dispatches[address(site)] = context(role, push)

        if self.matches_code_windows(NPC_OVERLAY_DRAW_WINDOWS):
            viewport_getter = NPC_OVERLAY_DRAW_WINDOWS[1][0]
            for site, (push, take_address, role) in NPC_OVERLAY_DRAW_SITES.items():
                operand = self.indirect_call_source(site, None)
                receiver = self.pushed_register(push)
                if operand is None or receiver is None or take_address not in self.decoded_instructions:
                    continue
                load = self.instruction(take_address)
                if load.mnemonic != "lea":
                    continue
                slot, source = load.operands
                if (slot.type != X86_OP_REG or not is_base_relative_word(source, receiver, draw_field)
                        or not is_base_relative_word(operand, slot.reg, 0)):
                    continue
                getter = self.instruction(take_address + load.size)
                if (getter is not None and getter.mnemonic == "call" and immediate(getter) == viewport_getter
                        and self.pushed_register(site - 1) == X86_REG_EAX):
                    dispatches[address(site)] = {**context(role, push), "field_address_load": address(take_address)}
        return dict(sorted(dispatches.items()))

    def report_drawable_update_dispatches(self):
        if not self.matches_code_windows((DRAWABLE_UPDATE_WINDOW,)):
            return {}
        return {
            address(site): {"update": role, "drawable_field_offset": field, "arguments": ["viewport", "drawable"]}
            for site, (load, field, role) in DRAWABLE_UPDATE_SITES.items()
            if self.calls_object_field(site, field, receiver_argument=1, load_site=load)
        }

    def report_particle_callback_dispatches(self):
        dispatches = {}
        for window, sites in PARTICLE_CALLBACK_WINDOWS.items():
            if not self.matches_code_windows((window,)):
                continue
            for site, load, field, push, role in sites:
                if self.calls_object_field(site, field, load_site=load, receiver_push=push):
                    dispatches[address(site)] = {"callback": role, "callback_field_offset": field}
        return dict(sorted(dispatches.items()))

    def report_focus_callback_dispatches(self):
        if not self.matches_code_windows((FOCUS_REGISTRATION,)):
            return {}
        registrations = defaultdict(dict)
        for call, kind_site in FOCUS_REGISTRATION_KIND_PUSHES.items():
            callback_site = kind_site - 5
            if not all(va in self.decoded_instructions for va in (call, kind_site, callback_site)):
                continue
            invoke, kind, callback = (self.instruction(va) for va in (call, kind_site, callback_site))
            if (invoke.mnemonic != "call" or immediate(invoke) != FOCUS_REGISTRATION[0]
                    or kind.mnemonic != "push" or callback.mnemonic != "push"):
                continue
            target = immediate(callback)
            if callback_site in self.entries.get(target, {}).get("focus_callbacks", ()):
                registrations[immediate(kind)][address(call)] = address(target)

        dispatches = {}
        for window, (site, array_slot, count_slot, kind, role) in FOCUS_DISPATCH_WINDOWS.items():
            operand = self.indirect_call_source(site, None)
            if operand is None or operand.type != X86_OP_MEM or operand.size != 4:
                continue
            mem = operand.mem
            if ((mem.base, mem.index, mem.scale, mem.disp, mem.segment) != (X86_REG_ESI, X86_REG_EAX, 1, 0, 0)
                    or not self.matches_code_windows((window,))):
                continue
            dispatches[address(site)] = {
                "callback": role, "array_slot": address(array_slot), "count_slot": address(count_slot),
                "record_size": 0x14, "argument_offset": 4, "registrations": registrations[kind],
            }
        return dispatches

    def report_presentation_dispatches(self, renderer_installations):
        dispatches = self.report_focus_callback_dispatches()
        for window, sites in PRESENTATION_RECORD_CALLBACK_WINDOWS.items():
            if not self.matches_code_windows((window,)):
                continue
            for site, load, base, displacement, field, role in sites:
                source = self.indirect_call_source(site, load)
                if source is not None and is_base_relative_word(source, base, displacement):
                    dispatches[address(site)] = {"callback": role, "callback_field_offset": field}

        callback_slot, context_slot = 0x6DCBAC, 0x6DCBA8
        source = self.indirect_call_source(0x46D936, 0x46D926)
        if (source is not None and absolute_memory_address(source) == callback_slot
                and self.matches_code_windows(SCREENSHOT_CALLBACK_WINDOWS)
                and self.matches_absolute_global_references(callback_slot, (0x46D811, 0x46D927))
                and self.matches_absolute_global_references(context_slot, (0x46D817, 0x46D931))):
            capture = {
                "callback": "finish_framebuffer_sample", "callback_slot": address(callback_slot),
                "argument_slot": address(context_slot), "installing_write": address(0x46D80F),
            }
            if 0x46DB65 in self.entries.get(0x46D950, {}).get("screenshot_capture_callbacks", ()):
                capture["stock_target"] = address(0x46D950)
            dispatches[address(0x46D936)] = capture

        cursor_slots = [address(0x6F7C34), address(0x6F7C40)]
        if all(slot in renderer_installations for slot in cursor_slots):
            for window, (site, store, installations, role) in CURSOR_RUN_DISPATCH_WINDOWS.items():
                source = self.indirect_call_source(site, None)
                if (source is not None and is_base_relative_word(source, X86_REG_ESP, 0x14)
                        and store in self.decoded_instructions and self.matches_code_windows((window,))):
                    targets = {renderer_installations[slot]["stores"][address(write)]
                               for slot, write in zip(cursor_slots, installations)}
                    dispatches[address(site)] = {
                        "callback": role, "stack_write": address(store), "renderer_slots": cursor_slots,
                        "installed_targets": sorted(targets),
                    }
        return dict(sorted(dispatches.items()))

    def report_forwarded_callback_dispatches(self):
        dispatches = {}
        for window, sites in FORWARDED_CALLBACK_WINDOWS.items():
            if not self.matches_code_windows((window,)):
                continue
            for site, load, frame, depth, argument, role in sites:
                source = self.indirect_call_source(site, load)
                offset = depth + 4 * (argument + 1)
                if source is not None and is_base_relative_word(source, frame, offset):
                    dispatches[address(site)] = {
                        "callback": role, "caller": address(window[0]), "callback_argument": argument,
                        "callback_load": address(load if load is not None else site),
                        "frame_register": self.instruction(site).reg_name(frame), "frame_offset": offset,
                    }
        return dict(sorted(dispatches.items()))

    def report_direct_callback_callers(self, routines, routine_field, argument_field):
        callers = {}
        for routine, index in routines.items():
            for site in self.entries.get(routine, {}).get("direct_calls", ()):
                callers[address(site)] = {
                    routine_field: address(routine),
                    argument_field: index,
                    "origins": [
                        {"push": address(push), "target": address(target)}
                        for push, target in sorted(self.callback_argument_pushes.get(site, ()))
                    ],
                }
        return dict(sorted(callers.items()))

    def report_crt_comparison_dispatches(self, callers, forwarded):
        dispatches = {}
        for site, callback in forwarded.items():
            routine = int(callback["caller"], 16)
            forward_call = None
            if routine == 0x5663A3:
                # The small-partition helper receives the parent sort's fourth argument.
                if (self.entries.get(routine, {}).get("direct_calls", set()) != {0x5662A5} or
                        self.decoded_instructions.get(0x56629F) != 3 or
                        self.image.read(0x56629F, 6) != b"\xff\x75\x14\x57\x56\x53"):
                    continue
                routine, forward_call = 0x56624F, address(0x5662A5)
            if callback["callback_argument"] != CRT_COMPARISON_ARGUMENTS.get(routine):
                continue
            routine = address(routine)
            direct = {site: row["origins"] for site, row in callers.items() if row["routine"] == routine}
            if not direct:
                continue
            dispatch = {
                "callback": callback["callback"],
                "routine": routine,
                "direct_callers": list(direct),
                "verified_targets": sorted({origin["target"] for origins in direct.values() for origin in origins}),
                "unverified_direct_callers": [site for site, origins in direct.items() if not origins],
            }
            if forward_call is not None:
                dispatch["forward_call"] = forward_call
            dispatches[site] = dispatch
        return dict(sorted(dispatches.items()))

    def section_transfer_records(self, column, role, index=None):
        info = self.indexed_callback_fields.get(column)
        if info is None:
            return None
        table, stride, count = info
        offset = column - table
        rows = range(count) if index is None else (index,)
        records = []
        for row in rows:
            if row >= count:
                return None
            start = table + row * stride
            name_pointer, = struct.unpack("<I", self.image.read(start, 4))
            target, = struct.unpack("<I", self.image.read(start + offset, 4))
            name = original_ascii_name(self.image, name_pointer)
            if name is None or not target:
                return None
            record = {"record": address(start), "name": name, "stock_target": address(target)}
            if stride == 12:
                record["section_id"], = struct.unpack("<I", self.image.read(start + 4, 4))
            records.append(record)
        return {"transfer": role, "table": address(table), "record_size": stride, "records": records}

    def callback_loop_column(self, site, start, copy, advance):
        operand = self.indirect_call_source(site, None)
        if operand is None or not all(point in self.decoded_instructions for point in (start, advance)):
            return None
        initial = self.instruction(start)
        if initial.mnemonic != "mov":
            return None
        base, seed = initial.operands
        if base.type != X86_OP_REG or seed.type != X86_OP_IMM:
            return None
        register = base.reg
        if copy is not None:
            move = self.instruction(copy)
            if move is None or move.mnemonic != "mov" or copy not in self.decoded_instructions:
                return None
            destination, source = move.operands
            if destination.type != X86_OP_REG or source.type != X86_OP_REG or source.reg != register:
                return None
            register = destination.reg
        if operand.type != X86_OP_MEM or not is_base_relative_word(operand, register, operand.mem.disp):
            return None
        column = (seed.imm + operand.mem.disp) & 0xFFFFFFFF
        table = self.indexed_callback_fields.get(column)
        move = self.instruction(advance)
        if table is not None and move.mnemonic == "add":
            destination, stride = move.operands
            if (destination.type == X86_OP_REG and destination.reg == register
                    and stride.type == X86_OP_IMM and stride.imm == table[1]):
                return column
        return None

    def report_registered_game_dispatches(self):
        dispatches = {}
        for site, (role, field, base, index, scale, windows) in GAME_INDEXED_DISPATCHES.items():
            table = self.indexed_callback_fields.get(field)
            source = self.indirect_call_source(site, None)
            if table is None or source is None or source.type != X86_OP_MEM or source.size != 4:
                continue
            mem = source.mem
            if ((mem.base, mem.index, mem.scale, mem.disp, mem.segment) != (base, index, scale, field, 0)
                    or not self.matches_code_windows(windows)):
                continue
            start, stride, rows = table
            dispatches[address(site)] = {
                "callback": role, "table": address(start), "row_size": stride, "callback_field_offset": field - start,
                "registered_targets": {
                    str(row): address(target)
                    for row in range(rows) if (target := struct.unpack("<I", self.image.read(field + row * stride, 4))[0])
                },
            }

        if self.matches_code_windows((THING_ATTRIBUTE_DISPATCH_WINDOW,)):
            if column := self.callback_loop_column(0x44CED6, 0x44CE4E, None, 0x44CE8C):
                records = self.section_transfer_records(column, "parse_client_thing_attribute")
                if records is not None:
                    dispatches[address(0x44CED6)] = {"callback": records["transfer"], "table": records["table"],
                                                     "records": records["records"], "row_size": records["record_size"]}

        source = self.indirect_call_source(0x443BA0, None)
        if (self.console_command_callbacks and source is not None and is_base_relative_word(source, X86_REG_ESI, 0x14)
                and self.matches_code_windows((CONSOLE_LEAF_DISPATCH_WINDOW,))):
            dispatches[address(0x443BA0)] = {
                "callback": "run_console_command_leaf", "root_table": address(CONSOLE_COMMAND_ROOT),
                "row_size": 24, "callback_field_offset": 0x14,
                "registered_callback_rows": len(self.console_command_callbacks),
            }

        return dict(sorted(dispatches.items()))

    def report_pending_packet_disposal(self):
        slot = PENDING_PACKET_DISPOSAL_SLOT
        initializer = PENDING_PACKET_QUEUE_INITIALIZER[0]
        if (not self.matches_code_windows((PENDING_PACKET_QUEUE_INITIALIZER,))
                or not self.matches_absolute_global_references(slot, PENDING_PACKET_DISPOSAL_REFERENCES)):
            return {}
        callers = self.entries.get(initializer)
        stock_inactive = (self.is_zero_filled_global_word(slot)
                          and callers == {"direct_calls": set(PLAYER_PACKET_QUEUE_ALLOCATION_CALLS)}
                          and not self.jumps.get(initializer) and not self.conditional_jumps.get(initializer)
                          and self.matches_absolute_global_references(initializer, ())
                          and self.matches_code_windows((PLAYER_PACKET_QUEUE_ALLOCATIONS,)))
        dispatches = {}
        for site, (role, window) in PENDING_PACKET_DISPOSAL_DISPATCHES.items():
            source = self.indirect_call_source(site, None)
            if (source is not None and absolute_memory_address(source) == slot
                    and self.matches_code_windows((window,))):
                dispatches[address(site)] = {
                    "callback": role, "callback_slot": address(slot), "installing_write": address(0x4208DE),
                    "callback_argument_of_initializer": 1,
                }
                if stock_inactive:
                    dispatches[address(site)]["stock_callback"] = None
                    dispatches[address(site)]["stock_initializer_calls"] = [
                        address(call) for call in PLAYER_PACKET_QUEUE_ALLOCATION_CALLS
                    ]
        return dispatches

    def report_section_transfer_dispatches(self):
        dispatches = {}
        for site, (role, window, start, copy, advance) in SECTION_TRANSFER_LOOPS.items():
            if self.matches_code_windows((window,)):
                column = self.callback_loop_column(site, start, copy, advance)
                if column is not None and (records := self.section_transfer_records(column, role)):
                    dispatches[address(site)] = records

        column = CLIENT_SAVE_TRANSFER_COLUMN
        site = CLIENT_SAVE_PREVIEW_TRANSFER
        if self.matches_code_windows((SAVE_PREVIEW_TRANSFER_WINDOW,)):
            operand = self.indirect_call_source(site, None)
            if operand is not None and absolute_memory_address(operand) == column + 12 and (
                records := self.section_transfer_records(column, "read_save_preview", index=1)
            ):
                dispatches[address(site)] = records

        site = CLIENT_SAVE_LOAD_TRANSFER
        if self.matches_code_windows((CLIENT_SAVE_LOAD_TRANSFER_WINDOW,)):
            operand = self.indirect_call_source(site, None)
            if (operand is not None and operand.type == X86_OP_MEM and operand.size == 4
                    and not operand.mem.base and not operand.mem.segment and operand.mem.disp == column
                    and operand.mem.index == X86_REG_EAX and operand.mem.scale == 4
                    and (records := self.section_transfer_records(column, "read_client_save"))):
                dispatches[address(site)] = records
        return dict(sorted(dispatches.items()))

    def crt_float_format_installations(self):
        if not self.matches_code_windows((CRT_FLOAT_FORMAT_INSTALLATION,)):
            return {}
        installations = {}
        for site, load in CRT_FLOAT_FORMAT_STORES.items():
            store = self.instruction(site)
            if store is None or store.mnemonic != "mov":
                continue
            destination, source = store.operands
            slot = absolute_memory_address(destination)
            if slot is None or destination.size != 4:
                continue
            if load is not None:
                move = self.instruction(load)
                if move is None or move.mnemonic != "mov":
                    continue
                register, value = move.operands
                if source.type != X86_OP_REG or register.type != X86_OP_REG or source.reg != register.reg:
                    continue
                source = value
            if source.type == X86_OP_IMM:
                installations[slot] = {"installation": address(site), "installed_target": address(source.imm & 0xFFFFFFFF)}
        return installations

    def report_crt_error_dialog_dispatches(self):
        if not self.matches_code_windows((CRT_ERROR_DIALOG_WINDOW,)):
            return {}
        library_push = self.instruction(CRT_ERROR_DIALOG_LIBRARY)
        library = original_ascii_name(self.image, immediate(library_push)) if library_push and library_push.mnemonic == "push" else None
        if library is None:
            return {}
        dispatches = {}
        for site, (load, name_push, publication) in CRT_ERROR_DIALOG_CALLS.items():
            operand = self.indirect_call_source(site, load)
            if operand is None:
                continue
            slot = absolute_memory_address(operand)
            push, store = self.instruction(name_push), self.instruction(publication)
            if slot is None or push.mnemonic != "push" or store.mnemonic != "mov":
                continue
            destination, source = store.operands
            name = original_ascii_name(self.image, immediate(push))
            if (name is not None and destination.size == 4 and absolute_memory_address(destination) == slot
                    and source.type == X86_OP_REG and source.reg == X86_REG_EAX):
                dispatches[address(site)] = {
                    "callback": name, "library": library, "slot": address(slot),
                    "lookup_name": address(name_push), "publication": address(publication),
                }
        return dispatches

    def report_crt_exception_dispatches(self):
        dispatches = {}
        for window, sites in CRT_SEH3_SCOPE_DISPATCHES.items():
            if not self.matches_code_windows((window,)):
                continue
            for site, base, index, field, role in sites:
                operand = self.indirect_call_source(site, None)
                if (operand is not None and operand.type == X86_OP_MEM and operand.size == 4
                        and not operand.mem.segment and operand.mem.base == base and operand.mem.index == index
                        and operand.mem.scale == 4 and operand.mem.disp == field):
                    dispatches[address(site)] = {
                        "callback": role, "scope_table_offset": 8, "scope_index_offset": 12,
                        "scope_row_size": 12, "callback_field_offset": field,
                    }
        for window, sites in CRT_SIGNAL_DISPATCHES.items():
            if not self.matches_code_windows((window,)):
                continue
            for site, role, arguments in sites:
                operand = self.indirect_call_source(site, None)
                if operand is not None and operand.type == X86_OP_REG and operand.reg == X86_REG_EBX:
                    dispatches[address(site)] = {"callback": role, "arguments": arguments}
        for window, (site, context) in CRT_CPP_TAIL_DISPATCHES.items():
            if self.indirect.get(site) == "jmp" and self.matches_code_windows((window,)):
                operand = self.instruction(site).operands[0]
                if operand.type == X86_OP_REG and operand.reg == X86_REG_EAX:
                    dispatches[address(site)] = context

        site, field = 0x566709, 0x18
        if (self.indirect.get(site) == "jmp" and self.matches_code_windows((
                CRT_THREAD_RECORD_CALLBACKS[0x566668][2], CRT_TRANSLATOR_FRAME_WINDOW))
                and is_base_relative_word(self.instruction(site).operands[0], X86_REG_EBX, field)):
            handler = CRT_TRANSLATOR_FRAME_WINDOW[0]
            registration = CRT_TRANSLATOR_HANDLER_INSTALLATION
            continuation_store = CRT_TRANSLATOR_CONTINUATION_STORE
            continuation = CRT_TRANSLATOR_CONTINUATION
            context = {
                "callback": "resume_translator_frame", "continuation_offset": field,
                "stock_continuation": address(continuation), "installation": address(continuation_store),
            }
            if (self.entries.get(handler) == {"manual_exception_frame_callbacks": {registration}}
                    and not self.jumps.get(handler) and not self.conditional_jumps.get(handler)
                    and self.matches_absolute_global_references(handler, (registration + 3,))
                    and self.matches_absolute_global_references(continuation, (continuation_store + 3,))
                    and continuation in self.decoded_instructions and continuation in self.names):
                context["fixed_stock_continuation"] = address(continuation)
                context["handler_registration"] = address(registration)
            dispatches[address(site)] = context
        site = 0x56940F
        if self.matches_code_windows((CRT_CPP_COMPATIBILITY_WINDOW,)):
            operand = self.indirect_call_source(site, 0x5693F2)
            if operand is not None and is_base_relative_word(operand, X86_REG_ECX, 8):
                dispatches[address(site)] = {
                    "callback": "forward_cpp_exception_to_compatible_handler",
                    "exception_record_descriptor_offset": 0x1C, "descriptor_callback_offset": 8,
                }
        return dispatches

    def report_crt_numeric_dispatches(self):
        dispatches = {}
        site = 0x56891C
        if self.matches_code_windows((CRT_PROCESSOR_FEATURE_WINDOW,)):
            operand = self.indirect_call_source(site, None)
            if operand is not None and operand.type == X86_OP_REG and operand.reg == X86_REG_EAX:
                module = original_ascii_name(self.image, immediate(self.instruction(0x5688FB)))
                name = original_ascii_name(self.image, immediate(self.instruction(0x56890A)))
                if module and name:
                    dispatches[address(site)] = {
                        "callback": name, "library": module, "loader_call": address(0x568910),
                        "feature_argument": 0, "fallback": address(0x5688BD),
                    }

        table = CRT_X87_OPERAND_CLASS_TABLE
        if self.image.read(table, 16) != bytes((8, 4, 8, 8, 8, 4, 8, 8, 0, 4, 12, 8, 0, 4, 12, 8)):
            return dispatches
        for window, (site, operands) in CRT_X87_OPERATION_DISPATCHES.items():
            if (self.indirect.get(site) == "jmp" and self.matches_code_windows((window,))
                    and is_base_relative_word(self.instruction(site).operands[0], X86_REG_EBX, 0)):
                dispatches[address(site)] = {
                    "callback": "x87_operation_for_operand_classes", "operand_count": operands,
                    "class_offset_table": address(table), "operation_table_offset": 16, "entry_count": 4 ** operands,
                }
        return dispatches

    def report_crt_runtime_dispatches(self):
        float_installations = self.crt_float_format_installations()
        dispatches = self.report_crt_error_dialog_dispatches()
        dispatches.update(self.report_crt_exception_dispatches())
        dispatches.update(self.report_crt_numeric_dispatches())
        for window, sites in CRT_GLOBAL_CALLBACK_WINDOWS.items():
            if not self.matches_code_windows((window,)):
                continue
            for site, load, slot, role in sites:
                operand = self.indirect_call_source(site, load)
                if operand is None or operand.size != 4 or absolute_memory_address(operand) != slot:
                    continue
                context = {"callback": role, "slot": address(slot)}
                if initial := self.image.read(slot, 4):
                    stock_target, = struct.unpack("<I", initial)
                    context["initial_target"] = address(stock_target) if stock_target else None
                context.update(float_installations.get(slot, {}))
                dispatches[address(site)] = context
        for window, (site, load, role, bounds) in CRT_ARRAY_CALLBACK_WINDOWS.items():
            if not self.matches_code_windows((window,)):
                continue
            operand = self.indirect_call_source(site, load)
            if operand is not None and is_base_relative_word(operand, X86_REG_ESI, 0):
                dispatches[address(site)] = {"callback": role, **bounds}
        for site, (field, role, window) in CRT_THREAD_RECORD_CALLBACKS.items():
            if self.matches_code_windows((window,)) and self.calls_indirect_table_slot(site, field):
                dispatches[address(site)] = {"callback": role, "crt_thread_record_offset": field}
        return dict(sorted(dispatches.items()))

    def report_quest_preview_draw_dispatches(self):
        if not self.matches_code_windows(QUEST_PREVIEW_WINDOWS):
            return {}
        cached_types = {}
        for name_push, publication in QUEST_PREVIEW_CACHE_WRITES:
            push, store = self.instruction(name_push), self.instruction(publication)
            if push is None or store is None or push.mnemonic != "push" or store.mnemonic != "mov":
                continue
            slot = absolute_memory_address(store.operands[0])
            name = original_ascii_name(self.image, immediate(push))
            if slot is not None and name is not None:
                cached_types[slot] = (name, publication)

        dispatches = {}
        for site, (placement, reload) in QUEST_PREVIEW_DRAW_CALLS.items():
            if not self.calls_object_field(site, 0x12C, receiver_argument=1):
                continue
            move = self.instruction(reload)
            if move is None or move.mnemonic != "mov":
                continue
            slot = absolute_memory_address(move.operands[1])
            if slot not in cached_types:
                continue
            name, publication = cached_types[slot]
            dispatches[address(site)] = {
                "thing": name, "cache": address(slot), "publication": address(publication),
                "placement_call": address(placement), "cache_reload": address(reload),
                "drawable_field_offset": 0x12C, "arguments": ["viewport", "drawable"],
            }
        return dispatches

    def report(self):
        for start, end in self.code:
            self.walk(start, end)
        for slot in self.indirect_slots:
            section = self.image.section(slot, 4)
            if section is not None and not section.executable:
                destination, = struct.unpack("<I", self.image.read(slot, 4))
                self.add_entry(destination, "initial_global_callbacks", slot)
        for site, (slot, target, kind) in self.callback_stores.items():
            if slot in self.indirect_slots:
                self.add_entry(target, kind, site)
        renderer_installations, renderer_calls = self.report_renderer_callbacks()
        game_tail_dispatches = self.report_game_tail_dispatches()
        pickup_drop_dispatches = self.report_object_pickup_drop_dispatches()
        init_update_dispatches = self.report_object_init_update_dispatches()
        modifier_effect_dispatches = self.report_modifier_effect_dispatches()
        pending_packet_disposal_dispatches = self.report_pending_packet_disposal()
        crt_runtime_dispatches = self.report_crt_runtime_dispatches()
        vqa_surface_dispatches = self.report_vqa_movie_surface_dispatches()
        vqa_buffer_dispatch = self.report_vqa_movie_buffer_dispatch()
        vqa_stream_dispatches, vqa_inactive_cache_calls = self.report_vqa_movie_input_dispatches()
        vqa_audio_dispatches = self.report_vqa_movie_audio_dispatches()
        vqa_output_dispatch = self.report_vqa_movie_output_dispatch()
        vqa_inactive_surface_callbacks = self.report_vqa_inactive_surface_callbacks()
        vqa_directx_methods = self.report_com_methods(
            VQA_DIRECTX_WINDOWS, VQA_DIRECTX_CREATION_THUNKS, VQA_DIRECTX_METHOD_CALLS,
        )
        display_directdraw_methods = self.report_com_methods(
            DISPLAY_DIRECTDRAW_WINDOWS, DIRECTDRAW_CREATION_THUNKS, DISPLAY_DIRECTDRAW_METHOD_CALLS,
        )
        display_directdraw_methods.update(self.report_com_methods(
            DISPLAY_DIRECTDRAW_WINDOWS + DISPLAY_DIRECTDRAW_AUXILIARY_WINDOWS,
            DIRECTDRAW_CREATION_THUNKS,
            DISPLAY_DIRECTDRAW_AUXILIARY_METHOD_CALLS,
        ))
        directinput_methods = self.report_com_methods(
            DIRECTINPUT_WINDOWS, DIRECTINPUT_CREATION_THUNKS, DIRECTINPUT_METHOD_CALLS,
        )
        westwood_connection_point_methods = self.report_com_methods(
            WESTWOOD_CONNECTION_POINT_WINDOWS, {}, WESTWOOD_CONNECTION_POINT_METHOD_CALLS,
        )
        westwood_service_methods = self.report_com_methods(
            WESTWOOD_SERVICE_METHOD_WINDOWS, {}, WESTWOOD_SERVICE_METHOD_CALLS,
        )
        westwood_event_sink_add_refs = self.report_com_methods(
            WESTWOOD_EVENT_SINK_WINDOWS, {}, WESTWOOD_EVENT_SINK_METHOD_CALLS,
        )
        westwood_event_sink_inactive_queries = []
        map_start, map_end, _ = WESTWOOD_EVENT_SINK_INTERFACE_MAP
        map_section = self.image.section(map_start, map_end - map_start)
        if map_section is not None and not map_section.writable and self.matches_code_windows(WESTWOOD_EVENT_SINK_WINDOWS):
            westwood_event_sink_inactive_queries = [
                address(site) for site in WESTWOOD_EVENT_SINK_QUERY_CALLBACKS if self.indirect.get(site) == "call"
            ]
        audio_diagnostic_output_calls = []
        if self.matches_code_windows((AUDIO_DIAGNOSTIC_WINDOW,)):
            audio_diagnostic_output_calls = [
                address(site) for site in AUDIO_DIAGNOSTIC_CALLBACK_CALLS if self.indirect.get(site) == "call"
            ]
        forwarded_callbacks = self.report_forwarded_callback_dispatches()
        comparison_callers = self.report_direct_callback_callers(
            CRT_COMPARISON_ARGUMENTS, "routine", "comparator_argument",
        )
        visitor_dispatches = self.report_visitor_dispatches()
        code_and_data = merge_intervals(self.code + self.data_ranges)
        starts = [start for start, _ in code_and_data]
        entries = []
        for va, proofs in sorted(self.entries.items()):
            index = bisect_right(starts, va) - 1
            covered = index >= 0 and va < code_and_data[index][1]
            entry = {
                "address": address(va),
                "registered_names": self.names.get(va, []),
                "in_registered_range": covered,
                "references": {kind: [address(site) for site in sorted(sites)] for kind, sites in sorted(proofs.items())},
            }
            if names := self.verification_names.get(va):
                entry["verification_names"] = names
            entries.append(entry)
        internal_jump_joins, possible_tail_entries = {}, {}
        for dest, sites in sorted(self.jumps.items()):
            internal = sites & self.internal_jump_joins.get(dest, set())
            if internal:
                internal_jump_joins[address(dest)] = [address(site) for site in sorted(internal)]
            if dest in self.entries or dest in self.names:
                continue
            remaining = sites - internal
            if remaining:
                possible_tail_entries[address(dest)] = [address(site) for site in sorted(remaining)]
        fixed_reviewed_branches = {
            site for calls in self.reviewed_call_targets.values() for site, targets in calls.items() if len(targets) == 1
        }
        fixed_reviewed_branches.update(int(site, 16) for site in vqa_surface_dispatches)
        fixed_reviewed_branches.update(int(site, 16) for site in vqa_buffer_dispatch.get("calls", ()))
        fixed_reviewed_branches.update(int(site, 16) for site in vqa_stream_dispatches)
        fixed_reviewed_branches.update(int(site, 16) for site in vqa_audio_dispatches)
        fixed_reviewed_branches.update(int(site, 16) for site in vqa_output_dispatch.get("fixed_calls", ()))
        stock_object_parameter_parser_targets = {}
        for entry in (*pickup_drop_dispatches.values(), *init_update_dispatches.values()):
            candidates = entry.get("reachable_parameter_parsers", entry["parameter_parsers"])
            call = entry.get("parameter_parser_call")
            if call is not None and len(candidates) == 1:
                stock_object_parameter_parser_targets[call] = candidates[0]
        fixed_reviewed_branches.update(int(site, 16) for site in stock_object_parameter_parser_targets)
        fixed_reviewed_branches.update(int(site, 16) for site, entry in modifier_effect_dispatches.items()
                                       if "fixed_target" in entry)
        fixed_reviewed_branches.update(int(site, 16) for site, entry in crt_runtime_dispatches.items()
                                       if "fixed_stock_continuation" in entry)
        inactive_stock_branches = {int(site, 16) for site in vqa_inactive_cache_calls}
        inactive_stock_branches.update(int(site, 16) for site in vqa_output_dispatch.get("inactive_calls", ()))
        inactive_stock_branches.update(int(site, 16) for site in vqa_inactive_surface_callbacks)
        inactive_stock_branches.update(
            int(site, 16) for site, dispatch in pending_packet_disposal_dispatches.items()
            if "stock_callback" in dispatch and dispatch["stock_callback"] is None
        )
        register_import_calls = self.verified_register_import_calls()
        decoded_ranges = [(start, start + size) for start, size in self.decoded_instructions.items()]
        report = {
            "entries": entries,
            "executable_section_coverage": executable_section_coverage(self.image, self.code + self.executable_data),
            "decoded_executable_section_coverage": executable_section_coverage(
                self.image, decoded_ranges + self.executable_data),
            "possible_tail_entries": possible_tail_entries,
            "internal_jump_joins": internal_jump_joins,
            "undecoded_conditional_destinations": {
                address(dest): [address(site) for site in sorted(sites)]
                for dest, sites in sorted(self.conditional_jumps.items()) if dest not in self.decoded_instructions
            },
            "unresolved_indirect_sites": {
                address(site): kind for site, kind in sorted(self.indirect.items())
                if site not in self.switches and site not in self.resolved_register_branches and site not in fixed_reviewed_branches
                and site not in register_import_calls and site not in inactive_stock_branches
            },
            "register_import_calls": {address(site): address(slot) for site, slot in sorted(register_import_calls.items())},
            "indexed_callback_calls": {
                address(site): table for site, table in sorted(self.indexed_callback_calls.items())
            },
            "westwood_com_interface_calls": {
                address(site): {"interface": interface, "object_slot": address(slot), "vtable_offset": offset}
                for site, (interface, slot, offset) in sorted(self.westwood_com_interface_calls.items())
            },
            "resolved_switches": [address(site) for site in sorted(self.switches)],
            "resolved_switch_targets": {
                address(site): [address(target) for target in targets]
                for site, targets in sorted(self.switches.items())
            },
            "resolved_register_branches": [address(site) for site in sorted(self.resolved_register_branches)],
            "drawable_update_installations": {
                address(site): {"offset": offset, "target": address(target)}
                for site, (offset, target) in sorted(self.drawable_update_installations.items())
            },
            "raster_register_call_slots": {
                address(site): [address(slot) for slot in sorted(slots)]
                for site, slots in sorted(self.raster_register_call_slots.items())
            },
            "renderer_callback_installations": renderer_installations,
            "renderer_indirect_calls": renderer_calls,
            "movie_completion_tail_dispatches": self.report_movie_completion_dispatch(),
            "game_loop_callback_dispatches": self.report_game_loop_callback_dispatches(),
            "game_tail_dispatches": game_tail_dispatches,
            "vqa_movie_surface_dispatches": vqa_surface_dispatches,
            "vqa_movie_buffer_dispatch": vqa_buffer_dispatch,
            "vqa_movie_stream_dispatches": vqa_stream_dispatches,
            "vqa_inactive_frame_cache_calls": vqa_inactive_cache_calls,
            "vqa_movie_audio_dispatches": vqa_audio_dispatches,
            "vqa_movie_output_dispatch": vqa_output_dispatch,
            "vqa_inactive_surface_callbacks": vqa_inactive_surface_callbacks,
            "vqa_directx_methods": vqa_directx_methods,
            "display_directdraw_methods": dict(sorted(display_directdraw_methods.items())),
            "directinput_methods": directinput_methods,
            "audio_driver_methods": self.report_audio_driver_methods(),
            "audio_object_callbacks": self.report_audio_object_callbacks(),
            "audio_diagnostic_output_calls": audio_diagnostic_output_calls,
            "westwood_connection_point_methods": westwood_connection_point_methods,
            "westwood_service_methods": westwood_service_methods,
            "westwood_service_callbacks": self.report_westwood_service_callbacks(),
            "game_stream_callbacks": self.report_game_stream_callbacks(),
            "lobby_discovery_delivery": self.report_lobby_discovery_delivery(),
            "westwood_event_sink_add_refs": westwood_event_sink_add_refs,
            "westwood_event_sink_inactive_queries": westwood_event_sink_inactive_queries,
            "object_damage_dispatches": self.report_object_damage_dispatches(),
            "object_collision_death_dispatches": self.report_object_collision_death_dispatches(),
            "object_transfer_dispatches": self.report_object_transfer_dispatches(),
            "object_use_dispatches": self.report_object_use_dispatches(),
            "object_pickup_drop_dispatches": pickup_drop_dispatches,
            "object_creation_dispatches": self.report_object_creation_dispatches(),
            "object_init_update_dispatches": init_update_dispatches,
            "modifier_parser_dispatches": self.report_modifier_parser_dispatches(),
            "modifier_effect_dispatches": modifier_effect_dispatches,
            "window_procedure_dispatches": self.report_window_procedure_dispatches(),
            "windows_ime_dispatches": self.report_windows_ime_dispatches(),
            "options_audio_checkbox_dispatches": self.report_options_audio_checkbox_dispatches(),
            "iterator_visitor_dispatches": visitor_dispatches,
            "iterator_visitor_callers": self.report_visitor_callers(visitor_dispatches),
            "menu_animation_dispatches": self.report_menu_animation_dispatches(),
            "registered_game_dispatches": self.report_registered_game_dispatches(),
            "pending_packet_disposal_dispatches": pending_packet_disposal_dispatches,
            "window_and_dialog_callbacks": self.report_window_and_dialog_callbacks(),
            "monster_action_dispatches": self.report_monster_action_dispatches(),
            "monster_definition_dispatches": self.report_monster_definition_dispatches(),
            "radial_push_dispatch": self.report_radial_push_dispatch(),
            "instant_spell_dispatch": self.report_instant_spell_dispatch(),
            "duration_spell_dispatches": self.report_duration_spell_dispatches(),
            "client_thing_draw_registrations": self.report_client_thing_draw_registrations(),
            "drawable_render_dispatches": self.report_drawable_render_dispatches(),
            "drawable_update_dispatches": self.report_drawable_update_dispatches(),
            "particle_callback_dispatches": self.report_particle_callback_dispatches(),
            "presentation_dispatches": self.report_presentation_dispatches(renderer_installations),
            "forwarded_callback_dispatches": forwarded_callbacks,
            "crt_comparison_callers": comparison_callers,
            "crt_comparison_dispatches": self.report_crt_comparison_dispatches(comparison_callers, forwarded_callbacks),
            "section_transfer_dispatches": self.report_section_transfer_dispatches(),
            "crt_runtime_dispatches": crt_runtime_dispatches,
            "quest_preview_draw_dispatches": self.report_quest_preview_draw_dispatches(),
            "stock_object_parameter_parser_targets": dict(sorted(stock_object_parameter_parser_targets.items())),
            **{
                f"{kind}_call_targets": {
                    address(site): [address(target) for target in targets]
                    for site, targets in sorted(calls.items())
                }
                for kind, calls in self.reviewed_call_targets.items()
            },
            "vqa_default_callback_installations": self.vqa_installation_report("vqa_default_callbacks"),
            "vqa_movie_callback_installations": self.vqa_installation_report("vqa_movie_callbacks"),
            "vqa_playback_callback_installations": self.vqa_installation_report("vqa_playback_callbacks"),
            "vqa_frame_cache_callback_installations": self.vqa_installation_report("vqa_frame_cache_callbacks"),
            "vqa_audio_buffer_callback_installations": self.vqa_installation_report("vqa_audio_buffer_callbacks"),
            "vqa_buffer_allocator_calls": [address(site) for site in sorted(self.vqa_buffer_allocator_calls)],
        }
        report["unresolved_indirect_contexts"] = unresolved_indirect_contexts(report, self.reviewed_call_targets)
        return report


def unresolved_indirect_contexts(report, reviewed_call_targets=()):
    """Point each indirect branch to the report fields that describe its dispatch."""
    unresolved = report["unresolved_indirect_sites"]
    contexts = defaultdict(set)

    def associate(source, sites):
        for site in unresolved.keys() & set(sites):
            contexts[site].add(source)

    site_maps = (
        "indexed_callback_calls", "westwood_com_interface_calls", "westwood_connection_point_methods",
        "westwood_service_methods", "westwood_service_callbacks",
        "game_stream_callbacks", "lobby_discovery_delivery",
        "westwood_event_sink_add_refs", "westwood_event_sink_inactive_queries", "renderer_indirect_calls",
        "movie_completion_tail_dispatches", "game_loop_callback_dispatches", "game_tail_dispatches",
        "vqa_directx_methods", "display_directdraw_methods", "directinput_methods",
        "audio_driver_methods", "audio_object_callbacks", "audio_diagnostic_output_calls",
        "monster_action_dispatches", "monster_definition_dispatches", "radial_push_dispatch",
        "quest_preview_draw_dispatches",
        "instant_spell_dispatch", "duration_spell_dispatches",
        "window_procedure_dispatches", "options_audio_checkbox_dispatches", "iterator_visitor_dispatches",
        "windows_ime_dispatches",
        "menu_animation_dispatches", "window_and_dialog_callbacks",
        "registered_game_dispatches", "pending_packet_disposal_dispatches",
        "modifier_parser_dispatches", "modifier_effect_dispatches",
        "drawable_render_dispatches", "drawable_update_dispatches", "particle_callback_dispatches",
        "presentation_dispatches",
        "forwarded_callback_dispatches",
        "crt_comparison_dispatches",
        "section_transfer_dispatches",
        "crt_runtime_dispatches",
        *(f"{kind}_call_targets" for kind in reviewed_call_targets),
    )
    for key in site_maps:
        associate(key, report.get(key, {}))
    movie_output = report.get("vqa_movie_output_dispatch", {})
    associate("vqa_movie_output_dispatch.runtime_targets", movie_output.get("runtime_targets", {}))
    parser = report.get("client_thing_draw_registrations", {}).get("parser_call")
    associate("client_thing_draw_registrations.parser_call", (parser,))

    object_contexts = {key: report.get(key, {}) for key in ("object_transfer_dispatches", "object_use_dispatches")}
    for key in ("object_damage_dispatches", "object_collision_death_dispatches", "object_pickup_drop_dispatches",
                "object_creation_dispatches", "object_init_update_dispatches"):
        object_contexts.update((f"{key}.{name}", record) for name, record in report.get(key, {}).items())
    for context, record in object_contexts.items():
        for field in ("calls", "context_by_call"):
            associate(f"{context}.{field}", record.get(field, ()))
        for field in ("call", "parameter_parser_call"):
            associate(f"{context}.{field}", (record.get(field),))
    return {site: sorted(sources) for site, sources in sorted(contexts.items())}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--exe", required=True, type=Path, help="private original GAME.EXE")
    parser.add_argument("--manifest", type=Path, default=Path(__file__).with_name("game-exe-functions.json"))
    parser.add_argument("--json", type=Path, help="write the address report to this path")
    args = parser.parse_args()

    try:
        original, catalog = args.exe.read_bytes(), args.manifest.read_bytes()
        manifest = json.loads(catalog)
        digest = hashlib.sha256(original).hexdigest()
        if manifest["schema"] != "opennox-game-exe-code-v2" or digest != manifest["file_sha256"]:
            raise ValueError("manifest schema or original GAME.EXE SHA-256 mismatch")
        image = PE32(original)
        if int(manifest["image_base"], 16) != image.base:
            raise ValueError("manifest image base does not match GAME.EXE")
        report = EntrySearch(image, manifest).report()
        report["game_exe_sha256"] = digest
        report["manifest_sha256"] = hashlib.sha256(catalog).hexdigest()
        if args.json:
            with args.json.open("x") as output:
                json.dump(report, output, indent=2)
                output.write("\n")
    except (KeyError, ValueError, OSError, struct.error) as exc:
        parser.exit(1, f"{exc}\n")

    entries = report["entries"]
    unregistered = [row for row in entries if not row["registered_names"]]
    print(f"Referenced entry addresses: {len(entries)} ({len(unregistered)} with no registered start)")
    print(f"Referenced addresses with a registered start: {len(entries) - len(unregistered)}/{len(entries)}")
    for section in report["executable_section_coverage"]:
        print(f"Verified {section['name']} bytes: {section['verified_bytes']}/{section['bytes']}")
    for section in report["decoded_executable_section_coverage"]:
        print(f"Decoded instruction and registered data bytes in {section['name']}: "
              f"{section['verified_bytes']}/{section['bytes']}")
    print(f"Spatial callback addresses: {sum('spatial_callbacks' in row['references'] for row in entries)}")
    print(f"Map wall callback addresses: {sum('map_wall_callbacks' in row['references'] for row in entries)}")
    print(f"World update packet callback addresses: {sum('world_update_packet_callbacks' in row['references'] for row in entries)}")
    print(f"Hash table visitor callback addresses: {sum('hash_table_visitor_callbacks' in row['references'] for row in entries)}")
    print(f"Comparator callback addresses: {sum('comparison_callbacks' in row['references'] for row in entries)}")
    comparison_callers = report["crt_comparison_callers"]
    print(f"CRT comparison callers with verified arguments: "
          f"{sum(bool(row['origins']) for row in comparison_callers.values())}/{len(comparison_callers)}")
    print(f"CRT comparison dispatches with traced direct callers: {len(report['crt_comparison_dispatches'])}")
    print(f"Instant spell callback addresses: {sum('instant_spell_callbacks' in row['references'] for row in entries)}")
    print(f"Duration spell callback addresses: {sum('duration_spell_callbacks' in row['references'] for row in entries)}")
    print(f"Plasma segment callback addresses: {sum('plasma_segment_callbacks' in row['references'] for row in entries)}")
    print(f"Menu animation callback addresses: {sum('menu_animation_callbacks' in row['references'] for row in entries)}")
    print(f"Rectangle drawing callback addresses: {sum('rectangle_drawing_callbacks' in row['references'] for row in entries)}")
    print(f"Cursor rendering callback addresses: {sum('cursor_render_callbacks' in row['references'] for row in entries)}")
    print(f"Audio voice callback addresses: {sum('audio_voice_callbacks' in row['references'] for row in entries)}")
    print(f"Audio context callback addresses: {sum('audio_context_callbacks' in row['references'] for row in entries)}")
    print(f"Default particle callback addresses: {sum('particle_default_callbacks' in row['references'] for row in entries)}")
    print(f"Miles audio callback addresses: {sum('miles_audio_callbacks' in row['references'] for row in entries)}")
    print(f"Focus callback addresses: {sum('focus_callbacks' in row['references'] for row in entries)}")
    print(f"Global callback addresses: {sum('global_callbacks' in row['references'] for row in entries)}")
    print(f"Initialized global callback addresses: {sum('initial_global_callbacks' in row['references'] for row in entries)}")
    print(f"Register-loaded global callback addresses: {sum('register_global_callbacks' in row['references'] for row in entries)}")
    print(f"Native window procedure addresses: {sum('native_window_procedure_callbacks' in row['references'] for row in entries)}")
    print(f"Default window procedure addresses: {sum('window_default_callbacks' in row['references'] for row in entries)}")
    print(f"WinMM timer callback addresses: {sum('winmm_timer_callbacks' in row['references'] for row in entries)}")
    print(f"Resolved register branches: {len(report['resolved_register_branches'])}")
    print(f"Register calls with proven DLL import slots: {len(report['register_import_calls'])}")
    print(f"CRT function range callbacks: {sum('crt_range_callbacks' in row['references'] for row in entries)}")
    print(f"CRT exit callback addresses: {sum('crt_atexit_callbacks' in row['references'] for row in entries)}")
    print(f"CRT thread callback addresses: {sum('crt_thread_callbacks' in row['references'] for row in entries)}")
    print(f"Win32 thread entry addresses: {sum('win32_thread_start_callbacks' in row['references'] for row in entries)}")
    print(f"Win32 unhandled exception filters: {sum('win32_unhandled_exception_filters' in row['references'] for row in entries)}")
    print(f"C++ exception handler addresses: {sum('cpp_exception_handlers' in row['references'] for row in entries)}")
    print(f"C++ unwind callback addresses: {sum('cpp_unwind_callbacks' in row['references'] for row in entries)}")
    print(f"C++ catch callback addresses: {sum('cpp_catch_callbacks' in row['references'] for row in entries)}")
    print(f"C++ exception destructor addresses: {sum('cpp_exception_destructors' in row['references'] for row in entries)}")
    print(f"VQA frame callback addresses: {sum('vqa_frame_callbacks' in row['references'] for row in entries)}")
    print(f"VQA surface callback addresses: {sum('vqa_surface_callbacks' in row['references'] for row in entries)}")
    print(f"VQA default callback installations: {len(report['vqa_default_callback_installations'])}")
    print(f"VQA movie callback installations: {len(report['vqa_movie_callback_installations'])}")
    print(f"VQA playback callback installations: {len(report['vqa_playback_callback_installations'])}")
    print(f"VQA frame cache callback installations: {len(report['vqa_frame_cache_callback_installations'])}")
    print(f"VQA audio buffer callback installations: {len(report['vqa_audio_buffer_callback_installations'])}")
    print(f"VQA decoder buffer allocator calls: {len(report['vqa_buffer_allocator_calls'])}")
    print(f"Westwood event sink methods: {sum('westwood_event_sink_methods' in row['references'] for row in entries)}")
    print(f"Indirect Westwood COM calls with a known interface: {len(report['westwood_com_interface_calls'])}")
    print(f"Westwood event connection and sink methods: "
          f"{len(report['westwood_connection_point_methods']) + len(report['westwood_event_sink_add_refs'])}")
    print(f"Westwood custom sink queries inactive in stock interface maps: "
          f"{len(report['westwood_event_sink_inactive_queries'])}")
    print(f"Indirect calls with a verified indexed callback table: {len(report['indexed_callback_calls'])}")
    print(f"Indirect renderer branches with verified installed choices: {len(report['renderer_indirect_calls'])}")
    print(f"Movie completion tails with verified installed choices: {len(report['movie_completion_tail_dispatches'])}")
    print(f"Clock and server tails with verified choices: {len(report['game_tail_dispatches'])}")
    print(f"VQA movie surface branches with fixed targets: {len(report['vqa_movie_surface_dispatches'])}")
    print(f"VQA stock movie calls using the verified allocator: {len(report['vqa_movie_buffer_dispatch'].get('calls', ()))}")
    print(f"VQA stock allocator calls with verified operations: {len(report['vqa_movie_buffer_dispatch'].get('operation_by_call', ()))}")
    print(f"VQA stock movie stream calls with fixed targets: {len(report['vqa_movie_stream_dispatches'])}")
    print(f"VQA movie input calls inactive in the stock frame cache mode: {len(report['vqa_inactive_frame_cache_calls'])}")
    print(f"VQA stock movie audio calls with fixed targets: {len(report['vqa_movie_audio_dispatches'])}")
    print(f"VQA stock movie output calls with fixed targets: {len(report['vqa_movie_output_dispatch'].get('fixed_calls', ()))}")
    print(f"VQA movie output and clock calls with verified choices: {len(report['vqa_movie_output_dispatch'].get('runtime_targets', ()))}")
    print(f"VQA movie output calls inactive in stock playback: {len(report['vqa_movie_output_dispatch'].get('inactive_calls', ()))}")
    print(f"VQA surface recovery callbacks inactive in stock playback: {len(report['vqa_inactive_surface_callbacks'])}")
    print(f"VQA DirectX calls with a verified interface method: {len(report['vqa_directx_methods'])}")
    print(f"Display DirectDraw calls with a verified interface method: {len(report['display_directdraw_methods'])}")
    print(f"DirectInput calls with a verified interface method: {len(report['directinput_methods'])}")
    print(f"Audio driver, object and diagnostic dispatches with context: "
          f"{len(report['audio_driver_methods']) + len(report['audio_object_callbacks']) + len(report['audio_diagnostic_output_calls'])}")
    print(f"Object damage and damage sound dispatches: "
          f"{sum(len(kind['calls']) for kind in report['object_damage_dispatches'].values())}")
    print(f"Object collision and death dispatches: "
          f"{sum(len(kind['calls']) for kind in report['object_collision_death_dispatches'].values())}")
    print(f"Object transfer dispatches: {len(report['object_transfer_dispatches'].get('context_by_call', ()))}")
    print(f"Object use dispatches: {len(report['object_use_dispatches'].get('context_by_call', ()))}")
    print(f"Object pickup and drop dispatches: "
          f"{sum(len(kind['context_by_call']) for kind in report['object_pickup_drop_dispatches'].values())}")
    print(f"Object creation and archive attribute dispatches: {len(report['object_creation_dispatches'])}")
    print(f"Object init and update dispatches: "
          f"{sum(len(kind['context_by_call']) for kind in report['object_init_update_dispatches'].values())}")
    print(f"Object parameter parser calls with one stock target: {len(report['stock_object_parameter_parser_targets'])}")
    print(f"Raster calls with verified stack targets: {len(report['raster_stack_call_targets'])}")
    print(f"Important sends with verified stack targets: {len(report['important_send_stack_call_targets'])}")
    print(f"Floor stamp dispatches with verified targets: {len(report['floor_draw_register_call_targets']) + len(report['floor_copy_stack_call_targets'])}")
    print(f"Unregistered addresses within other verified ranges: {sum(r['in_registered_range'] for r in unregistered)}")
    print(f"Verified internal jump destinations in overlapping ranges: {len(report['internal_jump_joins'])}")
    print(f"Other jump destinations requiring entry review: {len(report['possible_tail_entries'])}")
    print(f"Conditional destinations without a decoded instruction: {len(report['undecoded_conditional_destinations'])}")
    print(f"Resolved switches: {len(report['resolved_switches'])}")
    print(f"Indirect sites without a resolved target: {len(report['unresolved_indirect_sites'])}")
    print(f"Indirect sites with verified dispatch context: {len(report['unresolved_indirect_contexts'])}")
    print(f"Indirect sites without verified dispatch context: "
          f"{len(report['unresolved_indirect_sites']) - len(report['unresolved_indirect_contexts'])}")


if __name__ == "__main__":
    main()

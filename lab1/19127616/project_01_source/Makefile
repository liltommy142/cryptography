CXXFLAGS ?= -O2 -Wall -Wextra -Wpedantic
ROOT ?= .
BITS ?= 512

SRC := $(ROOT)/src
FIPS := $(ROOT)/lib/fips202
BUILD := bin/build
COMMON_SRC := $(FIPS)/prng.cpp $(FIPS)/fips202.c
COMMON_HEADERS := $(FIPS)/prng.h $(FIPS)/fips202.h
DH_SRC := $(SRC)/main_dh.cpp $(SRC)/dh.cpp $(SRC)/big_uint.cpp
DH_HEADERS := $(SRC)/dh.h $(SRC)/big_uint.h

ifneq (,$(findstring mingw,$(shell $(CXX) -dumpmachine)))
EXE := .exe
LDLIBS += -lbcrypt
endif

.PHONY: all dh prng run-dh run-prng clean
all: dh prng

dh: $(BUILD)/dh$(EXE)
prng: $(BUILD)/prng$(EXE)

$(BUILD):
	mkdir -p "$@"

$(BUILD)/dh$(EXE): $(DH_SRC) $(COMMON_SRC) $(DH_HEADERS) $(COMMON_HEADERS) Makefile | $(BUILD)
	$(CXX) $(CPPFLAGS) $(CXXFLAGS) -std=c++14 -I"$(FIPS)" $(LDFLAGS) $(DH_SRC) $(COMMON_SRC) $(LDLIBS) -o "$@"

$(BUILD)/prng$(EXE): $(SRC)/main_prng.cpp $(COMMON_SRC) $(COMMON_HEADERS) Makefile | $(BUILD)
	$(CXX) $(CPPFLAGS) $(CXXFLAGS) -std=c++14 -I"$(FIPS)" $(LDFLAGS) $(SRC)/main_prng.cpp $(COMMON_SRC) $(LDLIBS) -o "$@"

run-dh: dh
	./$(BUILD)/dh$(EXE) "$(BITS)"

run-prng: prng
	./$(BUILD)/prng$(EXE)

clean:
	rm -f "$(BUILD)/dh" "$(BUILD)/dh.exe" "$(BUILD)/prng" "$(BUILD)/prng.exe"


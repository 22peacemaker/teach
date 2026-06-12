# Build llama.cpp via the llama-go bindings, per platform:
#   macOS          -> Metal (+ Accelerate/BLAS), statically linked
#   Linux/Windows  -> CUDA (cuBLAS)
#
# The submodule points at our fork (22peacemaker/llama-go, branch
# macos-static-linkage), which fixes static linkage on macOS: darwin-specific
# cgo LDFLAGS (no GNU --start-group/-lgomp), -std=c++17, and the Makefile
# copies libggml-blas.a for Metal builds. Because the cgo directives in the
# binding carry all include/lib paths and frameworks, plain `go build`/`go test`
# works on macOS without any CGO env vars.
#
# Windows requires an MSYS2/MinGW environment (make, cmake, gcc) —
# cgo needs a GCC-compatible toolchain there anyway.
#
# On Linux/Windows (CUDA), go builds additionally need:
#   CGO_LDFLAGS="-lcublas -lcudart -L/usr/local/cuda/lib64"

binding_dir := "teach-ai/bindings/llama-go"

default:
    @just --list

# Initialize git submodules (llama-go + nested llama.cpp)
init:
    git submodule update --init --recursive

# Build libbinding.a with GPU support for the current platform
[macos]
build-llama: init
    cd {{binding_dir}} && make BUILD_TYPE=metal libbinding.a

[linux]
build-llama: init
    cd {{binding_dir}} && make BUILD_TYPE=cublas libbinding.a

[windows]
build-llama: init
    cd {{binding_dir}} && CMAKE_ARGS='-G "MSYS Makefiles"' make BUILD_TYPE=cublas libbinding.a

# CPU-only build (fallback, works everywhere)
build-llama-cpu: init
    cd {{binding_dir}} && make libbinding.a

clean-llama:
    cd {{binding_dir}} && make clean

# Run teach-ai tests on the GPU. Requires `just build-llama` once and the
# model under ./models/ (the test skips itself if the model is missing).
test-teach-ai:
    cd teach-ai && go test -run TestLocalProvider_Complete -v ./

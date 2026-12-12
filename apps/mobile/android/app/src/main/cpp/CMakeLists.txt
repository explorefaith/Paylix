cmake_minimum_required(VERSION 3.22.1)
project(paylix_core)

# The Rust library is built ahead of time by scripts/build-rust-android.sh
# and copied into src/main/jniLibs/<abi>/libpaylix_core.so.
# CMake only needs to exist so Gradle treats this as a native project;
# the .so files are packaged directly by AGP.
add_library(paylix_core SHARED IMPORTED)
set_target_properties(paylix_core PROPERTIES IMPORTED_LOCATION
    ${CMAKE_CURRENT_SOURCE_DIR}/../jniLibs/${ANDROID_ABI}/libpaylix_core.so)

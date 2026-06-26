#!/bin/bash
#-------------------------------------------------------------------------
function test()
{
    if [ $1 != 0 ]; then
        RED "err:$1  ... go failed above line $2"
        exit
    fi
}
#-------------------------------------------------------------------------
if [ -d build ]; then
    ask "clean" 2
    if [ $? != 0 ]; then
        YELLOW "cleaning"
        rm -rf build
    fi
fi
#-------------------------------------------------------------------------

mkdir build
cd build

unset CFLAGS
unset CXXFLAGS
unset CMAKE_CXX_FLAGS
unset CMAKE_C_FLAGS
unset CXX_FLAGS
unset C_FLAGS

#cmake --debug-output -DBUILD_EXAMPLES=OFF  -DCMAKE_BUILD_TYPE=Debug ..
cmake  -DBUILD_EXAMPLES=OFF  -DCMAKE_BUILD_TYPE=Debug ..
ret=$?
test $ret $LINENO

#make SHELL='/bin/bash -x'  -j3  # inspect gcc options passed in
make  -j3
ret=$?
test $ret $LINENO

freeUSB
#pkill -f  BetterSerialPlotter

echo $PISSWORD | sudo -S make install
ret=$?
test $ret  $LINENO

cd ..
echo $PISSWORD | sudo -S cp ./build/BetterSerialPlotter /usr/local/bin
which BetterSerialPlotter
 

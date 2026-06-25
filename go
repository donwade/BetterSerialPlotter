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

export CFLAGS="-g -std=gnu17"
export CXXFLAGS="-g -std=gnu++17"

cmake  -DCMAKE_BUILD_TYPE=Debug ..
ret=$?
test $ret $LINENO
make -j3
ret=$?
test $ret $LINENO

killit BetterSerialPlotter
echo $PISSWORD | sudo -S make install
ret=$?
test $ret  $LINENO

cd ..
echo $PISSWORD | sudo -S cp ./build/BetterSerialPlotter /usr/local/bin
which BetterSerialPlotter
 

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
    ask "clean"
    if [ $? != 0 ]; then
        YELLOW "cleaning"
        rm -rf build
    fi
fi
#-------------------------------------------------------------------------

mkdir build
cd build

export CFLAGS="-std=gnu17"
export CXXFLAGS="-std=gnu++17"

cmake ..
ret=$?
test $ret $LINENO
make -j3
ret=$?
test $ret $LINENO
sudo make install
ret=$?
test $ret  $LINENO

cd ..
echo $PISSWORD | sudo -S cp ./build/BetterSerialPlotter /usr/local/bin
which BetterSerialPlotter
 

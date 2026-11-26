package ifacea

type U interface{ M() } // want "unused: interface 'U' is declared but not used within the package"

package a

type vcs int

const (
	bazaar vcs = iota
	fossil
	git
	mercurial
	subversion
	darcs
)

func f1(v vcs) {
	switch v { //@ diag(re`^missing cases in expression switch: mercurial, darcs$`)
	case bazaar:
	case fossil:
	case git:
	case subversion:
	}
}

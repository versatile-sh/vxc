//go:build unix

package relink

type consts struct {
	STEXT, STEXTFIPSSTART, STEXTFIPSEND, STEXTEND, SELFRXSECT, SGOSTRING, SGCBITS, SRODATA, SRODATAFIPSSTART, SRODATAEND, SSTRING, SPCLNTAB, SELFROSECT, SRODATARELRO, STYPE, SGOFUNC, SELFRELROSECT, SBUILDINFO, SFIPSINFO, SELFSECT, SMODULEDATA, SELFGOT, SNOPTRDATA, SNOPTRDATAFIPSSTART, SNOPTRDATAFIPS, SNOPTRDATAFIPSEND, SNOPTRDATAEND, SDATA, SDATAFIPSSTART, SDATAFIPS, SDATAFIPSEND, SDATAEND, SXCOFFTOC, SBSS, SNOPTRBSS, SGCMASK, Slibfuzzer8bitCounter, ScoverageCounter, STLSBSS, SFirstUnallocated, SDYNIMPORT, RAddr, RAddroff, RSize, RCall, RConst, RPcrel, RTlsLe, RGotpcrel, RMethodoff, RUsetype, RUseiface, RUseifacemethod, RUsenamedmethod, RInitorder, RKeep, RGotoff, ElfRelocOffset, RCallind uint32
}

func (k *consts) set(c []uint32) bool {
	fields := []*uint32{&k.STEXT, &k.STEXTFIPSSTART, &k.STEXTFIPSEND, &k.STEXTEND, &k.SELFRXSECT, &k.SGOSTRING, &k.SGCBITS, &k.SRODATA, &k.SRODATAFIPSSTART, &k.SRODATAEND, &k.SSTRING, &k.SPCLNTAB, &k.SELFROSECT, &k.SRODATARELRO, &k.STYPE, &k.SGOFUNC, &k.SELFRELROSECT, &k.SBUILDINFO, &k.SFIPSINFO, &k.SELFSECT, &k.SMODULEDATA, &k.SELFGOT, &k.SNOPTRDATA, &k.SNOPTRDATAFIPSSTART, &k.SNOPTRDATAFIPS, &k.SNOPTRDATAFIPSEND, &k.SNOPTRDATAEND, &k.SDATA, &k.SDATAFIPSSTART, &k.SDATAFIPS, &k.SDATAFIPSEND, &k.SDATAEND, &k.SXCOFFTOC, &k.SBSS, &k.SNOPTRBSS, &k.SGCMASK, &k.Slibfuzzer8bitCounter, &k.ScoverageCounter, &k.STLSBSS, &k.SFirstUnallocated, &k.SDYNIMPORT, &k.RAddr, &k.RAddroff, &k.RSize, &k.RCall, &k.RConst, &k.RPcrel, &k.RTlsLe, &k.RGotpcrel, &k.RMethodoff, &k.RUsetype, &k.RUseiface, &k.RUseifacemethod, &k.RUsenamedmethod, &k.RInitorder, &k.RKeep, &k.RGotoff, &k.ElfRelocOffset, &k.RCallind}
	if len(c) != len(fields) {
		return false
	}
	for i, p := range fields {
		*p = c[i]
	}
	return true
}

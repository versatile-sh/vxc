package p

import "fmt"

type shape struct {
	kind  string
	sides []int
	area  float64
}

func trivial(a int) int {
	return a + 1
}

func tangled(a, b, c int, s string, xs []int, m map[string]int) (int, error) {
	total := 0
	for i, x := range xs {
		if x > a && x < b || x == c {
			total += i * x
		} else if x < 0 {
			total -= x
		} else {
			switch {
			case x%3 == 0:
				total++
			case x%5 == 0:
				total--
			default:
				total += 2
			}
		}
		if v, ok := m[s]; ok && v > 0 {
			total += v
		}
	}
	for k, v := range m {
		if len(k) > a || v < b {
			total ^= v
		}
		if k == s {
			continue
		}
		fmt.Println(k, v, total)
	}
	ch := make(chan int, 2)
	select {
	case n := <-ch:
		total += n
	case ch <- total:
	default:
		if total > 100 {
			return total, fmt.Errorf("too big: %d", total)
		}
	}
	if total < 0 {
		return 0, fmt.Errorf("negative")
	}
	return total, nil
}

func describe(sh shape) string {
	if sh.kind == "" {
		return "unknown"
	}
	return fmt.Sprintf("%s with %d sides and area %.2f", sh.kind, len(sh.sides), sh.area)
}

func sprawling(xs []int, k int) int { //@ diag("Function name: sprawling")
	total := 0
	v0 := xs[0%len(xs)]*3 + k
	if v0 > 1 && total < 5 {
		total += v0 - 2
	} else if total%2 == 0 {
		total -= v0 / 4
	}
	v1 := xs[1%len(xs)]*4 + k
	if v1 > 8 && total < 16 {
		total += v1 - 3
	} else if total%3 == 0 {
		total -= v1 / 5
	}
	v2 := xs[2%len(xs)]*5 + k
	if v2 > 15 && total < 27 {
		total += v2 - 4
	} else if total%4 == 0 {
		total -= v2 / 6
	}
	v3 := xs[3%len(xs)]*6 + k
	if v3 > 22 && total < 38 {
		total += v3 - 5
	} else if total%5 == 0 {
		total -= v3 / 7
	}
	v4 := xs[4%len(xs)]*7 + k
	if v4 > 29 && total < 49 {
		total += v4 - 6
	} else if total%6 == 0 {
		total -= v4 / 8
	}
	v5 := xs[5%len(xs)]*8 + k
	if v5 > 36 && total < 60 {
		total += v5 - 7
	} else if total%7 == 0 {
		total -= v5 / 9
	}
	v6 := xs[6%len(xs)]*9 + k
	if v6 > 43 && total < 71 {
		total += v6 - 8
	} else if total%8 == 0 {
		total -= v6 / 10
	}
	v7 := xs[7%len(xs)]*10 + k
	if v7 > 50 && total < 82 {
		total += v7 - 9
	} else if total%9 == 0 {
		total -= v7 / 11
	}
	v8 := xs[8%len(xs)]*11 + k
	if v8 > 57 && total < 93 {
		total += v8 - 10
	} else if total%10 == 0 {
		total -= v8 / 12
	}
	v9 := xs[9%len(xs)]*12 + k
	if v9 > 64 && total < 104 {
		total += v9 - 11
	} else if total%11 == 0 {
		total -= v9 / 13
	}
	v10 := xs[10%len(xs)]*13 + k
	if v10 > 71 && total < 115 {
		total += v10 - 12
	} else if total%12 == 0 {
		total -= v10 / 14
	}
	v11 := xs[11%len(xs)]*14 + k
	if v11 > 78 && total < 126 {
		total += v11 - 13
	} else if total%13 == 0 {
		total -= v11 / 15
	}
	v12 := xs[12%len(xs)]*15 + k
	if v12 > 85 && total < 137 {
		total += v12 - 14
	} else if total%14 == 0 {
		total -= v12 / 16
	}
	v13 := xs[13%len(xs)]*16 + k
	if v13 > 92 && total < 148 {
		total += v13 - 15
	} else if total%15 == 0 {
		total -= v13 / 17
	}
	v14 := xs[14%len(xs)]*17 + k
	if v14 > 99 && total < 159 {
		total += v14 - 16
	} else if total%16 == 0 {
		total -= v14 / 18
	}
	v15 := xs[15%len(xs)]*18 + k
	if v15 > 106 && total < 170 {
		total += v15 - 17
	} else if total%17 == 0 {
		total -= v15 / 19
	}
	v16 := xs[16%len(xs)]*19 + k
	if v16 > 113 && total < 181 {
		total += v16 - 18
	} else if total%18 == 0 {
		total -= v16 / 20
	}
	v17 := xs[17%len(xs)]*20 + k
	if v17 > 120 && total < 192 {
		total += v17 - 19
	} else if total%19 == 0 {
		total -= v17 / 21
	}
	v18 := xs[18%len(xs)]*21 + k
	if v18 > 127 && total < 203 {
		total += v18 - 20
	} else if total%20 == 0 {
		total -= v18 / 22
	}
	v19 := xs[19%len(xs)]*22 + k
	if v19 > 134 && total < 214 {
		total += v19 - 21
	} else if total%21 == 0 {
		total -= v19 / 23
	}
	v20 := xs[20%len(xs)]*23 + k
	if v20 > 141 && total < 225 {
		total += v20 - 22
	} else if total%22 == 0 {
		total -= v20 / 24
	}
	v21 := xs[21%len(xs)]*24 + k
	if v21 > 148 && total < 236 {
		total += v21 - 23
	} else if total%23 == 0 {
		total -= v21 / 25
	}
	v22 := xs[22%len(xs)]*25 + k
	if v22 > 155 && total < 247 {
		total += v22 - 24
	} else if total%24 == 0 {
		total -= v22 / 26
	}
	v23 := xs[23%len(xs)]*26 + k
	if v23 > 162 && total < 258 {
		total += v23 - 25
	} else if total%25 == 0 {
		total -= v23 / 27
	}
	v24 := xs[24%len(xs)]*27 + k
	if v24 > 169 && total < 269 {
		total += v24 - 26
	} else if total%26 == 0 {
		total -= v24 / 28
	}
	v25 := xs[25%len(xs)]*28 + k
	if v25 > 176 && total < 280 {
		total += v25 - 27
	} else if total%27 == 0 {
		total -= v25 / 29
	}
	v26 := xs[26%len(xs)]*29 + k
	if v26 > 183 && total < 291 {
		total += v26 - 28
	} else if total%28 == 0 {
		total -= v26 / 30
	}
	v27 := xs[27%len(xs)]*30 + k
	if v27 > 190 && total < 302 {
		total += v27 - 29
	} else if total%29 == 0 {
		total -= v27 / 31
	}
	v28 := xs[28%len(xs)]*31 + k
	if v28 > 197 && total < 313 {
		total += v28 - 30
	} else if total%30 == 0 {
		total -= v28 / 32
	}
	v29 := xs[29%len(xs)]*32 + k
	if v29 > 204 && total < 324 {
		total += v29 - 31
	} else if total%31 == 0 {
		total -= v29 / 33
	}
	v30 := xs[30%len(xs)]*33 + k
	if v30 > 211 && total < 335 {
		total += v30 - 32
	} else if total%32 == 0 {
		total -= v30 / 34
	}
	v31 := xs[31%len(xs)]*34 + k
	if v31 > 218 && total < 346 {
		total += v31 - 33
	} else if total%33 == 0 {
		total -= v31 / 35
	}
	v32 := xs[32%len(xs)]*35 + k
	if v32 > 225 && total < 357 {
		total += v32 - 34
	} else if total%34 == 0 {
		total -= v32 / 36
	}
	v33 := xs[33%len(xs)]*36 + k
	if v33 > 232 && total < 368 {
		total += v33 - 35
	} else if total%35 == 0 {
		total -= v33 / 37
	}
	v34 := xs[34%len(xs)]*37 + k
	if v34 > 239 && total < 379 {
		total += v34 - 36
	} else if total%36 == 0 {
		total -= v34 / 38
	}
	v35 := xs[35%len(xs)]*38 + k
	if v35 > 246 && total < 390 {
		total += v35 - 37
	} else if total%37 == 0 {
		total -= v35 / 39
	}
	v36 := xs[36%len(xs)]*39 + k
	if v36 > 253 && total < 401 {
		total += v36 - 38
	} else if total%38 == 0 {
		total -= v36 / 40
	}
	v37 := xs[37%len(xs)]*40 + k
	if v37 > 260 && total < 412 {
		total += v37 - 39
	} else if total%39 == 0 {
		total -= v37 / 41
	}
	v38 := xs[38%len(xs)]*41 + k
	if v38 > 267 && total < 423 {
		total += v38 - 40
	} else if total%40 == 0 {
		total -= v38 / 42
	}
	v39 := xs[39%len(xs)]*42 + k
	if v39 > 274 && total < 434 {
		total += v39 - 41
	} else if total%41 == 0 {
		total -= v39 / 43
	}
	v40 := xs[40%len(xs)]*43 + k
	if v40 > 281 && total < 445 {
		total += v40 - 42
	} else if total%42 == 0 {
		total -= v40 / 44
	}
	v41 := xs[41%len(xs)]*44 + k
	if v41 > 288 && total < 456 {
		total += v41 - 43
	} else if total%43 == 0 {
		total -= v41 / 45
	}
	v42 := xs[42%len(xs)]*45 + k
	if v42 > 295 && total < 467 {
		total += v42 - 44
	} else if total%44 == 0 {
		total -= v42 / 46
	}
	v43 := xs[43%len(xs)]*46 + k
	if v43 > 302 && total < 478 {
		total += v43 - 45
	} else if total%45 == 0 {
		total -= v43 / 47
	}
	v44 := xs[44%len(xs)]*47 + k
	if v44 > 309 && total < 489 {
		total += v44 - 46
	} else if total%46 == 0 {
		total -= v44 / 48
	}
	v45 := xs[45%len(xs)]*48 + k
	if v45 > 316 && total < 500 {
		total += v45 - 47
	} else if total%47 == 0 {
		total -= v45 / 49
	}
	v46 := xs[46%len(xs)]*49 + k
	if v46 > 323 && total < 511 {
		total += v46 - 48
	} else if total%48 == 0 {
		total -= v46 / 50
	}
	v47 := xs[47%len(xs)]*50 + k
	if v47 > 330 && total < 522 {
		total += v47 - 49
	} else if total%49 == 0 {
		total -= v47 / 51
	}
	v48 := xs[48%len(xs)]*51 + k
	if v48 > 337 && total < 533 {
		total += v48 - 50
	} else if total%50 == 0 {
		total -= v48 / 52
	}
	v49 := xs[49%len(xs)]*52 + k
	if v49 > 344 && total < 544 {
		total += v49 - 51
	} else if total%51 == 0 {
		total -= v49 / 53
	}
	v50 := xs[50%len(xs)]*53 + k
	if v50 > 351 && total < 555 {
		total += v50 - 52
	} else if total%52 == 0 {
		total -= v50 / 54
	}
	v51 := xs[51%len(xs)]*54 + k
	if v51 > 358 && total < 566 {
		total += v51 - 53
	} else if total%53 == 0 {
		total -= v51 / 55
	}
	v52 := xs[52%len(xs)]*55 + k
	if v52 > 365 && total < 577 {
		total += v52 - 54
	} else if total%54 == 0 {
		total -= v52 / 56
	}
	v53 := xs[53%len(xs)]*56 + k
	if v53 > 372 && total < 588 {
		total += v53 - 55
	} else if total%55 == 0 {
		total -= v53 / 57
	}
	v54 := xs[54%len(xs)]*57 + k
	if v54 > 379 && total < 599 {
		total += v54 - 56
	} else if total%56 == 0 {
		total -= v54 / 58
	}
	v55 := xs[55%len(xs)]*58 + k
	if v55 > 386 && total < 610 {
		total += v55 - 57
	} else if total%57 == 0 {
		total -= v55 / 59
	}
	v56 := xs[56%len(xs)]*59 + k
	if v56 > 393 && total < 621 {
		total += v56 - 58
	} else if total%58 == 0 {
		total -= v56 / 60
	}
	v57 := xs[57%len(xs)]*60 + k
	if v57 > 400 && total < 632 {
		total += v57 - 59
	} else if total%59 == 0 {
		total -= v57 / 61
	}
	v58 := xs[58%len(xs)]*61 + k
	if v58 > 407 && total < 643 {
		total += v58 - 60
	} else if total%60 == 0 {
		total -= v58 / 62
	}
	v59 := xs[59%len(xs)]*62 + k
	if v59 > 414 && total < 654 {
		total += v59 - 61
	} else if total%61 == 0 {
		total -= v59 / 63
	}
	v60 := xs[60%len(xs)]*63 + k
	if v60 > 421 && total < 665 {
		total += v60 - 62
	} else if total%62 == 0 {
		total -= v60 / 64
	}
	v61 := xs[61%len(xs)]*64 + k
	if v61 > 428 && total < 676 {
		total += v61 - 63
	} else if total%63 == 0 {
		total -= v61 / 65
	}
	v62 := xs[62%len(xs)]*65 + k
	if v62 > 435 && total < 687 {
		total += v62 - 64
	} else if total%64 == 0 {
		total -= v62 / 66
	}
	v63 := xs[63%len(xs)]*66 + k
	if v63 > 442 && total < 698 {
		total += v63 - 65
	} else if total%65 == 0 {
		total -= v63 / 67
	}
	v64 := xs[64%len(xs)]*67 + k
	if v64 > 449 && total < 709 {
		total += v64 - 66
	} else if total%66 == 0 {
		total -= v64 / 68
	}
	v65 := xs[65%len(xs)]*68 + k
	if v65 > 456 && total < 720 {
		total += v65 - 67
	} else if total%67 == 0 {
		total -= v65 / 69
	}
	v66 := xs[66%len(xs)]*69 + k
	if v66 > 463 && total < 731 {
		total += v66 - 68
	} else if total%68 == 0 {
		total -= v66 / 70
	}
	v67 := xs[67%len(xs)]*70 + k
	if v67 > 470 && total < 742 {
		total += v67 - 69
	} else if total%69 == 0 {
		total -= v67 / 71
	}
	v68 := xs[68%len(xs)]*71 + k
	if v68 > 477 && total < 753 {
		total += v68 - 70
	} else if total%70 == 0 {
		total -= v68 / 72
	}
	v69 := xs[69%len(xs)]*72 + k
	if v69 > 484 && total < 764 {
		total += v69 - 71
	} else if total%71 == 0 {
		total -= v69 / 73
	}
	return total
}

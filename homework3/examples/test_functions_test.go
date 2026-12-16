package main

import "testing"

func TestGenerated_test1_0(t *testing.T) {

	if got := test1(11); got != 12 {
		t.Fatalf("got %v, want 12", got)
	}
}

func TestGenerated_test1_1(t *testing.T) {

	if got := test1(10); got != 9 {
		t.Fatalf("got %v, want 9", got)
	}
}

func TestGenerated_test2_0(t *testing.T) {

	if got := test2(false, false); got != false {
		t.Fatalf("got %v, want false", got)
	}
}

func TestGenerated_test2_1(t *testing.T) {

	if got := test2(true, true); got != true {
		t.Fatalf("got %v, want true", got)
	}
}

func TestGenerated_test2_2(t *testing.T) {

	if got := test2(true, false); got != false {
		t.Fatalf("got %v, want false", got)
	}
}

func TestGenerated_testArithmetic_0(t *testing.T) {

	if got := testArithmetic(-12987370949541889, 4611682079428771840); got != 9 {
		t.Fatalf("got %v, want 9", got)
	}
}

func TestGenerated_testArithmetic_1(t *testing.T) {

	if got := testArithmetic(2708529408007569189, 281470681743360); got != 1 {
		t.Fatalf("got %v, want 1", got)
	}
}

func TestGenerated_testBitwise_0(t *testing.T) {

	if got := testBitwise(0, 2048); got != 4096 {
		t.Fatalf("got %v, want 4096", got)
	}
}

func TestGenerated_testBitwise_1(t *testing.T) {

	if got := testBitwise(0, 0); got != 0 {
		t.Fatalf("got %v, want 0", got)
	}
}

func TestGenerated_testCombined_0(t *testing.T) {

	if got := testCombined(0); got != 0 {
		t.Fatalf("got %v, want 0", got)
	}
}

func TestGenerated_testCombined_1(t *testing.T) {

	if got := testCombined(1); got != 1 {
		t.Fatalf("got %v, want 1", got)
	}
}

func TestGenerated_testCombined_2(t *testing.T) {

	if got := testCombined(2); got != 1 {
		t.Fatalf("got %v, want 1", got)
	}
}

func TestGenerated_testCombined_3(t *testing.T) {

	if got := testCombined(3); got != 6 {
		t.Fatalf("got %v, want 6", got)
	}
}

func TestGenerated_testCombined_4(t *testing.T) {

	if got := testCombined(4); got != 7 {
		t.Fatalf("got %v, want 7", got)
	}
}

func TestGenerated_testCombined_5(t *testing.T) {

	if got := testCombined(5); got != 5 {
		t.Fatalf("got %v, want 5", got)
	}
}

func TestGenerated_testComparisons_0(t *testing.T) {

	if got := testComparisons(0, 0); got != true {
		t.Fatalf("got %v, want true", got)
	}
}

func TestGenerated_testComparisons_1(t *testing.T) {

	if got := testComparisons(1, -2); got != true {
		t.Fatalf("got %v, want true", got)
	}
}

func TestGenerated_testComparisons_2(t *testing.T) {

	if got := testComparisons(-4611686018423160832, -9223372036850548736); got != true {
		t.Fatalf("got %v, want true", got)
	}
}

func TestGenerated_testComparisons_3(t *testing.T) {

	if got := testComparisons(-9223372036854775424, -9223372036854775168); got != true {
		t.Fatalf("got %v, want true", got)
	}
}

func TestGenerated_testComplexConditions_0(t *testing.T) {

	if got := testComplexConditions(-9223372036854775807, -9223372036854775808, -9223372036854775807); got != 1 {
		t.Fatalf("got %v, want 1", got)
	}
}

func TestGenerated_testComplexConditions_1(t *testing.T) {

	if got := testComplexConditions(-9220324971755794320, 9221587412796630095, 9221587412796630094); got != 1 {
		t.Fatalf("got %v, want 1", got)
	}
}

func TestGenerated_testComplexConditions_2(t *testing.T) {

	if got := testComplexConditions(-187484791625848009, -197054940834010313, -197054940834010313); got != 3 {
		t.Fatalf("got %v, want 3", got)
	}
}

func TestGenerated_testComplexConditions_3(t *testing.T) {

	if got := testComplexConditions(-1152930300699869186, -1152921504606846977, -1152921504606846977); got != 3 {
		t.Fatalf("got %v, want 3", got)
	}
}

func TestGenerated_testComplexConditions_4(t *testing.T) {

	if got := testComplexConditions(6917529027632693246, 6917529027632693246, 6917529027632693246); got != 2 {
		t.Fatalf("got %v, want 2", got)
	}
}

func TestGenerated_testComplexConditions_5(t *testing.T) {

	if got := testComplexConditions(9223372036720558078, 9223372036720558078, -9223372036720558079); got != 3 {
		t.Fatalf("got %v, want 3", got)
	}
}

func TestGenerated_testEdgeCases_0(t *testing.T) {

	if got := testEdgeCases(0); got != 0 {
		t.Fatalf("got %v, want 0", got)
	}
}

func TestGenerated_testEdgeCases_1(t *testing.T) {

	if got := testEdgeCases(-9223372036854775808); got != -1 {
		t.Fatalf("got %v, want -1", got)
	}
}

func TestGenerated_testEdgeCases_2(t *testing.T) {

	if got := testEdgeCases(1); got != 1 {
		t.Fatalf("got %v, want 1", got)
	}
}

func TestGenerated_testForLoop_0(t *testing.T) {

	if got := testForLoop(0); got != 1 {
		t.Fatalf("got %v, want 1", got)
	}
}

func TestGenerated_testForLoop_1(t *testing.T) {

	if got := testForLoop(1); got != 2 {
		t.Fatalf("got %v, want 2", got)
	}
}

func TestGenerated_testForLoop_2(t *testing.T) {

	if got := testForLoop(2); got != 4 {
		t.Fatalf("got %v, want 4", got)
	}
}

func TestGenerated_testForLoop_3(t *testing.T) {

	if got := testForLoop(3); got != 7 {
		t.Fatalf("got %v, want 7", got)
	}
}

func TestGenerated_testForLoop_4(t *testing.T) {

	if got := testForLoop(4); got != 28 {
		t.Fatalf("got %v, want 28", got)
	}
}

func TestGenerated_testForLoop_5(t *testing.T) {

	if got := testForLoop(5); got != 33 {
		t.Fatalf("got %v, want 33", got)
	}
}

func TestGenerated_testForLoop_6(t *testing.T) {

	if got := testForLoop(6); got != 198 {
		t.Fatalf("got %v, want 198", got)
	}
}

func TestGenerated_testForLoop_7(t *testing.T) {

	if got := testForLoop(7); got != 205 {
		t.Fatalf("got %v, want 205", got)
	}
}

func TestGenerated_testForLoop_8(t *testing.T) {

	if got := testForLoop(8); got != 1640 {
		t.Fatalf("got %v, want 1640", got)
	}
}

func TestGenerated_testForLoop_9(t *testing.T) {

	if got := testForLoop(9); got != 1649 {
		t.Fatalf("got %v, want 1649", got)
	}
}

func TestGenerated_testForLoop_10(t *testing.T) {

	if got := testForLoop(10); got != 16490 {
		t.Fatalf("got %v, want 16490", got)
	}
}

func TestGenerated_testForLoop_11(t *testing.T) {

	if got := testForLoop(11); got != 16501 {
		t.Fatalf("got %v, want 16501", got)
	}
}

func TestGenerated_testForLoop_12(t *testing.T) {

	if got := testForLoop(12); got != 198012 {
		t.Fatalf("got %v, want 198012", got)
	}
}

func TestGenerated_testForLoop_13(t *testing.T) {

	if got := testForLoop(13); got != 198025 {
		t.Fatalf("got %v, want 198025", got)
	}
}

func TestGenerated_testForLoop_14(t *testing.T) {

	if got := testForLoop(14); got != 2772350 {
		t.Fatalf("got %v, want 2772350", got)
	}
}

func TestGenerated_testInfiniteLoopBreak_0(t *testing.T) {

	if got := testInfiniteLoopBreak(0); got != 0 {
		t.Fatalf("got %v, want 0", got)
	}
}

func TestGenerated_testInfiniteLoopBreak_1(t *testing.T) {

	if got := testInfiniteLoopBreak(1); got != 1 {
		t.Fatalf("got %v, want 1", got)
	}
}

func TestGenerated_testInfiniteLoopBreak_2(t *testing.T) {

	if got := testInfiniteLoopBreak(2); got != 2 {
		t.Fatalf("got %v, want 2", got)
	}
}

func TestGenerated_testInfiniteLoopBreak_3(t *testing.T) {

	if got := testInfiniteLoopBreak(3); got != 3 {
		t.Fatalf("got %v, want 3", got)
	}
}

func TestGenerated_testInfiniteLoopBreak_4(t *testing.T) {

	if got := testInfiniteLoopBreak(4); got != 4 {
		t.Fatalf("got %v, want 4", got)
	}
}

func TestGenerated_testInfiniteLoopBreak_5(t *testing.T) {

	if got := testInfiniteLoopBreak(5); got != 5 {
		t.Fatalf("got %v, want 5", got)
	}
}

func TestGenerated_testInfiniteLoopBreak_6(t *testing.T) {

	if got := testInfiniteLoopBreak(6); got != 6 {
		t.Fatalf("got %v, want 6", got)
	}
}

func TestGenerated_testInfiniteLoopBreak_7(t *testing.T) {

	if got := testInfiniteLoopBreak(7); got != 7 {
		t.Fatalf("got %v, want 7", got)
	}
}

func TestGenerated_testInfiniteLoopBreak_8(t *testing.T) {

	if got := testInfiniteLoopBreak(8); got != 8 {
		t.Fatalf("got %v, want 8", got)
	}
}

func TestGenerated_testInfiniteLoopBreak_9(t *testing.T) {

	if got := testInfiniteLoopBreak(9); got != 9 {
		t.Fatalf("got %v, want 9", got)
	}
}

func TestGenerated_testInfiniteLoopBreak_10(t *testing.T) {

	if got := testInfiniteLoopBreak(10); got != 10 {
		t.Fatalf("got %v, want 10", got)
	}
}

func TestGenerated_testInfiniteLoopBreak_11(t *testing.T) {

	if got := testInfiniteLoopBreak(11); got != 11 {
		t.Fatalf("got %v, want 11", got)
	}
}

func TestGenerated_testInfiniteLoopBreak_12(t *testing.T) {

	if got := testInfiniteLoopBreak(12); got != 12 {
		t.Fatalf("got %v, want 12", got)
	}
}

func TestGenerated_testInfiniteLoopBreak_13(t *testing.T) {

	if got := testInfiniteLoopBreak(13); got != 13 {
		t.Fatalf("got %v, want 13", got)
	}
}

func TestGenerated_testInfiniteLoopBreak_14(t *testing.T) {

	if got := testInfiniteLoopBreak(14); got != 14 {
		t.Fatalf("got %v, want 14", got)
	}
}

func TestGenerated_testInfiniteLoopBreak_15(t *testing.T) {

	if got := testInfiniteLoopBreak(15); got != 15 {
		t.Fatalf("got %v, want 15", got)
	}
}

func TestGenerated_testInfiniteLoopBreak_16(t *testing.T) {

	if got := testInfiniteLoopBreak(16); got != 16 {
		t.Fatalf("got %v, want 16", got)
	}
}

func TestGenerated_testInfiniteLoopBreak_17(t *testing.T) {

	if got := testInfiniteLoopBreak(17); got != 17 {
		t.Fatalf("got %v, want 17", got)
	}
}

func TestGenerated_testInfiniteLoopBreak_18(t *testing.T) {

	if got := testInfiniteLoopBreak(18); got != 18 {
		t.Fatalf("got %v, want 18", got)
	}
}

func TestGenerated_testInfiniteLoopBreak_19(t *testing.T) {

	if got := testInfiniteLoopBreak(19); got != 19 {
		t.Fatalf("got %v, want 19", got)
	}
}

func TestGenerated_testInfiniteLoopBreak_20(t *testing.T) {

	if got := testInfiniteLoopBreak(20); got != 20 {
		t.Fatalf("got %v, want 20", got)
	}
}

func TestGenerated_testInfiniteLoopBreak_21(t *testing.T) {

	if got := testInfiniteLoopBreak(21); got != 21 {
		t.Fatalf("got %v, want 21", got)
	}
}

func TestGenerated_testInfiniteLoopBreak_22(t *testing.T) {

	if got := testInfiniteLoopBreak(22); got != 22 {
		t.Fatalf("got %v, want 22", got)
	}
}

func TestGenerated_testInfiniteLoopBreak_23(t *testing.T) {

	if got := testInfiniteLoopBreak(23); got != 23 {
		t.Fatalf("got %v, want 23", got)
	}
}

func TestGenerated_testInfiniteLoopBreak_24(t *testing.T) {

	if got := testInfiniteLoopBreak(24); got != 24 {
		t.Fatalf("got %v, want 24", got)
	}
}

func TestGenerated_testInfiniteLoopBreak_25(t *testing.T) {

	if got := testInfiniteLoopBreak(25); got != 25 {
		t.Fatalf("got %v, want 25", got)
	}
}

func TestGenerated_testInfiniteLoopBreak_26(t *testing.T) {

	if got := testInfiniteLoopBreak(26); got != 26 {
		t.Fatalf("got %v, want 26", got)
	}
}

func TestGenerated_testInfiniteLoopBreak_27(t *testing.T) {

	if got := testInfiniteLoopBreak(27); got != 27 {
		t.Fatalf("got %v, want 27", got)
	}
}

func TestGenerated_testInfiniteLoopBreak_28(t *testing.T) {

	if got := testInfiniteLoopBreak(28); got != 28 {
		t.Fatalf("got %v, want 28", got)
	}
}

func TestGenerated_testInfiniteLoopBreak_29(t *testing.T) {

	if got := testInfiniteLoopBreak(29); got != 29 {
		t.Fatalf("got %v, want 29", got)
	}
}

func TestGenerated_testInfiniteLoopBreak_30(t *testing.T) {

	if got := testInfiniteLoopBreak(30); got != 30 {
		t.Fatalf("got %v, want 30", got)
	}
}

func TestGenerated_testInfiniteLoopBreak_31(t *testing.T) {

	if got := testInfiniteLoopBreak(31); got != 31 {
		t.Fatalf("got %v, want 31", got)
	}
}

func TestGenerated_testInfiniteLoopBreak_32(t *testing.T) {

	if got := testInfiniteLoopBreak(32); got != 32 {
		t.Fatalf("got %v, want 32", got)
	}
}

func TestGenerated_testLogicalOps_0(t *testing.T) {

	if got := testLogicalOps(-9223372036854775808, 0); got != true {
		t.Fatalf("got %v, want true", got)
	}
}

func TestGenerated_testLogicalOps_1(t *testing.T) {

	if got := testLogicalOps(0, 0); got != false {
		t.Fatalf("got %v, want false", got)
	}
}

func TestGenerated_testLogicalOps_2(t *testing.T) {

	if got := testLogicalOps(144115188075855872, 0); got != false {
		t.Fatalf("got %v, want false", got)
	}
}

func TestGenerated_testLoopWithConcreteBoundAndSymbolicBranching_0(t *testing.T) {

	if got := testLoopWithConcreteBoundAndSymbolicBranching(false); got != 0 {
		t.Fatalf("got %v, want 0", got)
	}
}

func TestGenerated_testLoopWithSymbolicBoundAndSymbolicBranching_0(t *testing.T) {

	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()

	testLoopWithSymbolicBoundAndSymbolicBranching(11, false)
}

func TestGenerated_testLoopWithSymbolicBoundAndSymbolicBranching_1(t *testing.T) {

	if got := testLoopWithSymbolicBoundAndSymbolicBranching(0, false); got != 0 {
		t.Fatalf("got %v, want 0", got)
	}
}

func TestGenerated_testLoopWithSymbolicBoundAndSymbolicBranching_2(t *testing.T) {

	if got := testLoopWithSymbolicBoundAndSymbolicBranching(1, false); got != 0 {
		t.Fatalf("got %v, want 0", got)
	}
}

func TestGenerated_testLoopWithSymbolicBoundAndSymbolicBranching_3(t *testing.T) {

	if got := testLoopWithSymbolicBoundAndSymbolicBranching(1, true); got != 0 {
		t.Fatalf("got %v, want 0", got)
	}
}

func TestGenerated_testLoopWithSymbolicBoundAndSymbolicBranching_4(t *testing.T) {

	if got := testLoopWithSymbolicBoundAndSymbolicBranching(2, false); got != 0 {
		t.Fatalf("got %v, want 0", got)
	}
}

func TestGenerated_testLoopWithSymbolicBoundAndSymbolicBranching_5(t *testing.T) {

	if got := testLoopWithSymbolicBoundAndSymbolicBranching(2, true); got != 0 {
		t.Fatalf("got %v, want 0", got)
	}
}

func TestGenerated_testLoopWithSymbolicBoundAndSymbolicBranching_6(t *testing.T) {

	if got := testLoopWithSymbolicBoundAndSymbolicBranching(3, false); got != 0 {
		t.Fatalf("got %v, want 0", got)
	}
}

func TestGenerated_testLoopWithSymbolicBoundAndSymbolicBranching_7(t *testing.T) {

	if got := testLoopWithSymbolicBoundAndSymbolicBranching(4, false); got != 0 {
		t.Fatalf("got %v, want 0", got)
	}
}

func TestGenerated_testLoopWithSymbolicBoundAndSymbolicBranching_8(t *testing.T) {

	if got := testLoopWithSymbolicBoundAndSymbolicBranching(3, true); got != 2 {
		t.Fatalf("got %v, want 2", got)
	}
}

func TestGenerated_testLoopWithSymbolicBoundAndSymbolicBranching_9(t *testing.T) {

	if got := testLoopWithSymbolicBoundAndSymbolicBranching(5, false); got != 0 {
		t.Fatalf("got %v, want 0", got)
	}
}

func TestGenerated_testLoopWithSymbolicBoundAndSymbolicBranching_10(t *testing.T) {

	if got := testLoopWithSymbolicBoundAndSymbolicBranching(4, true); got != 2 {
		t.Fatalf("got %v, want 2", got)
	}
}

func TestGenerated_testLoopWithSymbolicBoundAndSymbolicBranching_11(t *testing.T) {

	if got := testLoopWithSymbolicBoundAndSymbolicBranching(6, false); got != 0 {
		t.Fatalf("got %v, want 0", got)
	}
}

func TestGenerated_testLoopWithSymbolicBoundAndSymbolicBranching_12(t *testing.T) {

	if got := testLoopWithSymbolicBoundAndSymbolicBranching(7, false); got != 0 {
		t.Fatalf("got %v, want 0", got)
	}
}

func TestGenerated_testLoopWithSymbolicBoundAndSymbolicBranching_13(t *testing.T) {

	if got := testLoopWithSymbolicBoundAndSymbolicBranching(5, true); got != 6 {
		t.Fatalf("got %v, want 6", got)
	}
}

func TestGenerated_testLoopWithSymbolicBoundAndSymbolicBranching_14(t *testing.T) {

	if got := testLoopWithSymbolicBoundAndSymbolicBranching(8, false); got != 0 {
		t.Fatalf("got %v, want 0", got)
	}
}

func TestGenerated_testLoopWithSymbolicBoundAndSymbolicBranching_15(t *testing.T) {

	if got := testLoopWithSymbolicBoundAndSymbolicBranching(6, true); got != 6 {
		t.Fatalf("got %v, want 6", got)
	}
}

func TestGenerated_testLoopWithSymbolicBoundAndSymbolicBranching_16(t *testing.T) {

	if got := testLoopWithSymbolicBoundAndSymbolicBranching(9, false); got != 0 {
		t.Fatalf("got %v, want 0", got)
	}
}

func TestGenerated_testLoopWithSymbolicBoundAndSymbolicBranching_17(t *testing.T) {

	if got := testLoopWithSymbolicBoundAndSymbolicBranching(10, false); got != 0 {
		t.Fatalf("got %v, want 0", got)
	}
}

func TestGenerated_testLoopWithSymbolicBoundAndSymbolicBranching_18(t *testing.T) {

	if got := testLoopWithSymbolicBoundAndSymbolicBranching(7, true); got != 12 {
		t.Fatalf("got %v, want 12", got)
	}
}

func TestGenerated_testMultipleReturns_0(t *testing.T) {

	if got := testMultipleReturns(-1); got != 1 {
		t.Fatalf("got %v, want 1", got)
	}
}

func TestGenerated_testMultipleReturns_1(t *testing.T) {

	if got := testMultipleReturns(0); got != 0 {
		t.Fatalf("got %v, want 0", got)
	}
}

func TestGenerated_testMultipleReturns_2(t *testing.T) {

	if got := testMultipleReturns(1); got != 2 {
		t.Fatalf("got %v, want 2", got)
	}
}

func TestGenerated_testNestedIf_0(t *testing.T) {

	if got := testNestedIf(1, 1); got != 1 {
		t.Fatalf("got %v, want 1", got)
	}
}

func TestGenerated_testNestedIf_1(t *testing.T) {

	if got := testNestedIf(1, 0); got != 2 {
		t.Fatalf("got %v, want 2", got)
	}
}

func TestGenerated_testNestedIf_2(t *testing.T) {

	if got := testNestedIf(0, 1); got != 3 {
		t.Fatalf("got %v, want 3", got)
	}
}

func TestGenerated_testNestedIf_3(t *testing.T) {

	if got := testNestedIf(0, 0); got != 4 {
		t.Fatalf("got %v, want 4", got)
	}
}

func TestGenerated_testSimpleSum_0(t *testing.T) {

	if got := testSimpleSum(-3.312084907083828e+270, 2.9187989073247437e+270); got != 1.2 {
		t.Fatalf("got %v, want 1.2", got)
	}
}

func TestGenerated_testSimpleSum_1(t *testing.T) {

	if got := testSimpleSum(9.908250313681767, -0); got != 1.1 {
		t.Fatalf("got %v, want 1.1", got)
	}
}

func TestGenerated_testSimpleSum_2(t *testing.T) {

	if got := testSimpleSum(-4.179499059216493e+137, 1.560874693107902e+144); got != 1.2 {
		t.Fatalf("got %v, want 1.2", got)
	}
}

func TestGenerated_testUnary_0(t *testing.T) {

	if got := testUnary(2); got != 1 {
		t.Fatalf("got %v, want 1", got)
	}
}

func TestGenerated_testUnary_1(t *testing.T) {

	if got := testUnary(1); got != -1 {
		t.Fatalf("got %v, want -1", got)
	}
}

func TestGenerated_testWhileLoop_0(t *testing.T) {

	if got := testWhileLoop(0); got != 0 {
		t.Fatalf("got %v, want 0", got)
	}
}

func TestGenerated_testWhileLoop_1(t *testing.T) {

	if got := testWhileLoop(1); got != 0 {
		t.Fatalf("got %v, want 0", got)
	}
}

func TestGenerated_testWhileLoop_2(t *testing.T) {

	if got := testWhileLoop(2); got != 1 {
		t.Fatalf("got %v, want 1", got)
	}
}

func TestGenerated_testWhileLoop_3(t *testing.T) {

	if got := testWhileLoop(3); got != 3 {
		t.Fatalf("got %v, want 3", got)
	}
}

func TestGenerated_testWhileLoop_4(t *testing.T) {

	if got := testWhileLoop(4); got != 6 {
		t.Fatalf("got %v, want 6", got)
	}
}

func TestGenerated_testWhileLoop_5(t *testing.T) {

	if got := testWhileLoop(5); got != 10 {
		t.Fatalf("got %v, want 10", got)
	}
}

func TestGenerated_testWhileLoop_6(t *testing.T) {

	if got := testWhileLoop(6); got != 15 {
		t.Fatalf("got %v, want 15", got)
	}
}

func TestGenerated_testWhileLoop_7(t *testing.T) {

	if got := testWhileLoop(7); got != 21 {
		t.Fatalf("got %v, want 21", got)
	}
}

func TestGenerated_testWhileLoop_8(t *testing.T) {

	if got := testWhileLoop(8); got != 28 {
		t.Fatalf("got %v, want 28", got)
	}
}

func TestGenerated_testWhileLoop_9(t *testing.T) {

	if got := testWhileLoop(9); got != 36 {
		t.Fatalf("got %v, want 36", got)
	}
}

func TestGenerated_testWhileLoop_10(t *testing.T) {

	if got := testWhileLoop(10); got != 45 {
		t.Fatalf("got %v, want 45", got)
	}
}

func TestGenerated_testWhileLoop_11(t *testing.T) {

	if got := testWhileLoop(11); got != 55 {
		t.Fatalf("got %v, want 55", got)
	}
}

func TestGenerated_testWhileLoop_12(t *testing.T) {

	if got := testWhileLoop(12); got != 66 {
		t.Fatalf("got %v, want 66", got)
	}
}

func TestGenerated_testWhileLoop_13(t *testing.T) {

	if got := testWhileLoop(13); got != 78 {
		t.Fatalf("got %v, want 78", got)
	}
}

func TestGenerated_testWhileLoop_14(t *testing.T) {

	if got := testWhileLoop(14); got != 91 {
		t.Fatalf("got %v, want 91", got)
	}
}

func TestGenerated_testWhileLoop_15(t *testing.T) {

	if got := testWhileLoop(15); got != 105 {
		t.Fatalf("got %v, want 105", got)
	}
}

func TestGenerated_testWhileLoop_16(t *testing.T) {

	if got := testWhileLoop(16); got != 120 {
		t.Fatalf("got %v, want 120", got)
	}
}

func TestGenerated_testWhileLoop_17(t *testing.T) {

	if got := testWhileLoop(17); got != 136 {
		t.Fatalf("got %v, want 136", got)
	}
}

func TestGenerated_testWhileLoop_18(t *testing.T) {

	if got := testWhileLoop(18); got != 153 {
		t.Fatalf("got %v, want 153", got)
	}
}

func TestGenerated_testWhileLoop_19(t *testing.T) {

	if got := testWhileLoop(19); got != 171 {
		t.Fatalf("got %v, want 171", got)
	}
}

func TestGenerated_testWhileLoop_20(t *testing.T) {

	if got := testWhileLoop(20); got != 190 {
		t.Fatalf("got %v, want 190", got)
	}
}

func TestGenerated_testWhileLoop_21(t *testing.T) {

	if got := testWhileLoop(21); got != 210 {
		t.Fatalf("got %v, want 210", got)
	}
}

func TestGenerated_testWhileLoop_22(t *testing.T) {

	if got := testWhileLoop(22); got != 231 {
		t.Fatalf("got %v, want 231", got)
	}
}

func TestGenerated_testWhileLoop_23(t *testing.T) {

	if got := testWhileLoop(23); got != 253 {
		t.Fatalf("got %v, want 253", got)
	}
}

func TestGenerated_testWhileLoop_24(t *testing.T) {

	if got := testWhileLoop(24); got != 276 {
		t.Fatalf("got %v, want 276", got)
	}
}

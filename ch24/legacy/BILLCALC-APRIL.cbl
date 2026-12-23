       IDENTIFICATION DIVISION.
       PROGRAM-ID. BILLCALC.
      * NIGHTLY BILL CALCULATION.
      * RATE CODES: R RESIDENTIAL, C COMMERCIAL, S SENIOR.
       ENVIRONMENT DIVISION.
       INPUT-OUTPUT SECTION.
       FILE-CONTROL.
           SELECT READING-FILE ASSIGN TO "READINGS"
               ORGANIZATION IS LINE SEQUENTIAL.
           SELECT BILL-FILE ASSIGN TO "BILLS"
               ORGANIZATION IS LINE SEQUENTIAL.
       DATA DIVISION.
       FILE SECTION.
       FD  READING-FILE.
       01  READING-REC.
           05  RD-ACCOUNT        PIC 9(7).
           05  RD-RATE-CODE      PIC X.
           05  RD-PREVIOUS       PIC 9(6).
           05  RD-CURRENT        PIC 9(6).
           05  RD-SOURCE         PIC X.
       FD  BILL-FILE.
       01  BILL-REC.
           05  BL-ACCOUNT        PIC 9(7).
           05  BL-USAGE          PIC 9(6).
           05  BL-AMOUNT         PIC 9(7)V99.
       WORKING-STORAGE SECTION.
       01  WS-EOF                PIC X VALUE "N".
       01  WS-USAGE              PIC 9(6) VALUE ZERO.
       01  WS-AMOUNT             PIC 9(7)V99 VALUE ZERO.
       PROCEDURE DIVISION.
       0000-MAIN.
           OPEN INPUT READING-FILE OUTPUT BILL-FILE.
           PERFORM 1000-READ-NEXT.
           PERFORM 2000-BILL-ONE UNTIL WS-EOF = "Y".
           CLOSE READING-FILE BILL-FILE.
           STOP RUN.
       1000-READ-NEXT.
           READ READING-FILE
               AT END MOVE "Y" TO WS-EOF.
       2000-BILL-ONE.
           PERFORM 3000-USAGE.
           PERFORM 4000-CHARGE.
           PERFORM 5000-SPECIAL.
           PERFORM 8000-WRITE-BILL.
           PERFORM 1000-READ-NEXT.
       3000-USAGE.
           IF RD-CURRENT < RD-PREVIOUS
               COMPUTE WS-USAGE = 1000000 - RD-PREVIOUS + RD-CURRENT
           ELSE
               COMPUTE WS-USAGE = RD-CURRENT - RD-PREVIOUS
           END-IF.
       4000-CHARGE.
           EVALUATE RD-RATE-CODE
               WHEN "R"
                   PERFORM 4100-RESIDENTIAL
               WHEN "C"
                   COMPUTE WS-AMOUNT = 26 + WS-USAGE * 0.0039
               WHEN "S"
                   PERFORM 4100-RESIDENTIAL
                   COMPUTE WS-AMOUNT = WS-AMOUNT * 0.85
           END-EVALUATE.
       4100-RESIDENTIAL.
           IF WS-USAGE > 5000
               COMPUTE WS-AMOUNT = 12.40 + 5000 * 0.0044
                   + (WS-USAGE - 5000) * 0.0069
           ELSE
               COMPUTE WS-AMOUNT = 12.40 + WS-USAGE * 0.0044
           END-IF.
       5000-SPECIAL.
      * PER BILLING MANAGER 03/94.
           IF RD-ACCOUNT = 0041877
               MOVE 120.00 TO WS-AMOUNT
           END-IF.
           IF RD-SOURCE = "E" AND WS-AMOUNT > 250.00
               MOVE 250.00 TO WS-AMOUNT
           END-IF.
       6000-DROUGHT-CHARGE.
           IF WS-USAGE > 10000
               COMPUTE WS-AMOUNT = WS-AMOUNT * 1.10
           END-IF.
       8000-WRITE-BILL.
           MOVE RD-ACCOUNT TO BL-ACCOUNT.
           MOVE WS-USAGE TO BL-USAGE.
           MOVE WS-AMOUNT TO BL-AMOUNT.
           WRITE BILL-REC.

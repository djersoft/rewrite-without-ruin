       IDENTIFICATION DIVISION.
       PROGRAM-ID. FEECALC.
      * LATE FEE FOR ONE ACCOUNT. KIND IS Q (QUOTE) OR C (CHARGE).
       ENVIRONMENT DIVISION.
       INPUT-OUTPUT SECTION.
       FILE-CONTROL.
           SELECT REQUESTS ASSIGN TO KEYBOARD
               ORGANIZATION IS LINE SEQUENTIAL.
           SELECT OPTIONAL FEELOG ASSIGN TO "FEELOG"
               ORGANIZATION IS LINE SEQUENTIAL.
       DATA DIVISION.
       FILE SECTION.
       FD  REQUESTS.
       01  REQ-REC.
           05  RQ-KIND           PIC X.
           05  RQ-ACCT           PIC 9(7).
           05  RQ-CLASS          PIC X.
           05  RQ-DAYS           PIC 9(3).
           05  RQ-BALANCE        PIC 9(7)V99.
       FD  FEELOG.
       01  LOG-REC.
           05  LG-ACCT           PIC 9(7).
           05  LG-FEE            PIC 9(5)V99.
       WORKING-STORAGE SECTION.
       01  WS-FEE                PIC 9(5)V99.
       01  WS-EOF                PIC X VALUE "N".
       PROCEDURE DIVISION.
       0000-MAIN.
           OPEN INPUT REQUESTS
           OPEN EXTEND FEELOG
           PERFORM 1000-READ
           PERFORM UNTIL WS-EOF = "Y"
               PERFORM 2000-FEE
               DISPLAY WS-FEE(1:)
               IF RQ-KIND = "C"
                   MOVE RQ-ACCT TO LG-ACCT
                   MOVE WS-FEE TO LG-FEE
                   WRITE LOG-REC
               END-IF
               PERFORM 1000-READ
           END-PERFORM
           CLOSE REQUESTS FEELOG
           STOP RUN.
       1000-READ.
           READ REQUESTS
               AT END MOVE "Y" TO WS-EOF
           END-READ.
       2000-FEE.
           MOVE 0 TO WS-FEE
           IF RQ-CLASS NOT = "R" AND NOT = "C" AND NOT = "S"
               MOVE 99999.99 TO WS-FEE
           ELSE
               IF RQ-DAYS > 15 AND RQ-BALANCE NOT < 5.00
                   PERFORM 2100-RATE
               END-IF
           END-IF.
       2100-RATE.
           IF RQ-DAYS > 60
               COMPUTE WS-FEE = RQ-BALANCE * 0.025
           ELSE
               COMPUTE WS-FEE = RQ-BALANCE * 0.015
           END-IF
           IF WS-FEE < 1.00
               MOVE 1.00 TO WS-FEE
           END-IF
           IF WS-FEE > 250.00
               MOVE 250.00 TO WS-FEE
           END-IF
           IF RQ-CLASS = "S"
               COMPUTE WS-FEE = WS-FEE / 2
           END-IF.

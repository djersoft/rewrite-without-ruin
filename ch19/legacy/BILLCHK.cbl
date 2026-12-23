       IDENTIFICATION DIVISION.
       PROGRAM-ID. BILLCHK.
      * LOOKS OVER THE METER READINGS BEFORE THE NIGHTLY BILLING.
       ENVIRONMENT DIVISION.
       INPUT-OUTPUT SECTION.
       FILE-CONTROL.
           SELECT READING-FILE ASSIGN TO "READINGS"
               ORGANIZATION IS LINE SEQUENTIAL.
       DATA DIVISION.
       FILE SECTION.
       FD  READING-FILE.
       01  READING-REC.
           05  RD-ACCOUNT        PIC 9(7).
           05  RD-CLASS          PIC X.
           05  RD-PREVIOUS       PIC 9(6).
           05  RD-CURRENT        PIC 9(6).
           05  RD-STATUS         PIC X.
       WORKING-STORAGE SECTION.
       01  WS-EOF                PIC X VALUE "N".
       01  WS-READ               PIC 9(6) VALUE ZERO.
       01  WS-ESTIMATED          PIC 9(6) VALUE ZERO.
       PROCEDURE DIVISION.
       0000-MAIN.
           DISPLAY "BILL001I CHECK STARTED".
           OPEN INPUT READING-FILE.
           PERFORM 1000-READ-NEXT.
           PERFORM 2000-CHECK UNTIL WS-EOF = "Y".
           CLOSE READING-FILE.
           DISPLAY "BILL099I CHECK ENDED, READ " WS-READ
               ", ESTIMATED " WS-ESTIMATED.
           STOP RUN.
       1000-READ-NEXT.
           READ READING-FILE
               AT END MOVE "Y" TO WS-EOF.
       2000-CHECK.
           ADD 1 TO WS-READ.
           IF RD-STATUS = "E"
               ADD 1 TO WS-ESTIMATED.
           IF RD-CLASS NOT = "R" AND RD-CLASS NOT = "S"
               AND RD-CLASS NOT = "C"
               DISPLAY "BILL020W " RD-ACCOUNT " HAS CLASS "
                   RD-CLASS.
           PERFORM 1000-READ-NEXT.

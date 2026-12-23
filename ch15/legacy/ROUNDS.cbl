       IDENTIFICATION DIVISION.
       PROGRAM-ID. ROUNDS.
      * STORES THE SAME RESULTS IN DIFFERENT KINDS OF FIELDS.
       ENVIRONMENT DIVISION.
       INPUT-OUTPUT SECTION.
       FILE-CONTROL.
           SELECT CASES ASSIGN TO KEYBOARD
               ORGANIZATION IS LINE SEQUENTIAL.
       DATA DIVISION.
       FILE SECTION.
       FD  CASES.
       01  CASE-REC.
           05  CS-AMOUNT         PIC S9(5)V99
                                 SIGN LEADING SEPARATE.
           05  CS-RATE           PIC 9V9(4).
           05  CS-DAYS           PIC 99.
       WORKING-STORAGE SECTION.
       01  WS-EOF                PIC X VALUE "N".
       01  WS-DAILY              PIC S9(5)V99.
       01  WS-OUT.
           05  OT-DROPPED        PIC S9(5)V99
                                 SIGN LEADING SEPARATE.
           05  OT-ROUNDED        PIC S9(5)V99
                                 SIGN LEADING SEPARATE.
           05  OT-EVEN           PIC S9(5)V99
                                 SIGN LEADING SEPARATE.
           05  OT-UNSIGNED       PIC 9(5)V99.
           05  OT-SMALL          PIC 9(2)V99.
           05  OT-DIVIDE-LAST    PIC S9(5)V99
                                 SIGN LEADING SEPARATE.
           05  OT-DIVIDE-FIRST   PIC S9(5)V99
                                 SIGN LEADING SEPARATE.
       PROCEDURE DIVISION.
       0000-MAIN.
           OPEN INPUT CASES
           PERFORM 1000-READ
           PERFORM UNTIL WS-EOF = "Y"
               PERFORM 2000-CASE
               DISPLAY WS-OUT
               PERFORM 1000-READ
           END-PERFORM
           CLOSE CASES
           STOP RUN.
       1000-READ.
           READ CASES
               AT END MOVE "Y" TO WS-EOF
           END-READ.
       2000-CASE.
           COMPUTE OT-DROPPED = CS-AMOUNT * CS-RATE
           COMPUTE OT-ROUNDED ROUNDED = CS-AMOUNT * CS-RATE
           COMPUTE OT-EVEN ROUNDED MODE IS NEAREST-EVEN
               = CS-AMOUNT * CS-RATE
           COMPUTE OT-UNSIGNED = CS-AMOUNT * CS-RATE
           COMPUTE OT-SMALL = CS-AMOUNT * CS-RATE
      * PART OF A MONTH: THE SAME SUM IN TWO DIFFERENT ORDERS.
           COMPUTE OT-DIVIDE-LAST = CS-AMOUNT * CS-DAYS / 30
           COMPUTE WS-DAILY = CS-AMOUNT / 30
           COMPUTE OT-DIVIDE-FIRST = WS-DAILY * CS-DAYS.

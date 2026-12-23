       IDENTIFICATION DIVISION.
       PROGRAM-ID. DUEDATE.
      * WHEN A BILL IS DUE, AND HOW LATE A PAYMENT IS.
       ENVIRONMENT DIVISION.
       INPUT-OUTPUT SECTION.
       FILE-CONTROL.
           SELECT CASES ASSIGN TO KEYBOARD
               ORGANIZATION IS LINE SEQUENTIAL.
       DATA DIVISION.
       FILE SECTION.
       FD  CASES.
       01  CASE-REC.
           05  CS-BILLED.
               10  CS-BILLED-YY  PIC 99.
               10  CS-BILLED-MM  PIC 99.
               10  CS-BILLED-DD  PIC 99.
           05  CS-PAID.
               10  CS-PAID-YY    PIC 99.
               10  CS-PAID-MM    PIC 99.
               10  CS-PAID-DD    PIC 99.
       WORKING-STORAGE SECTION.
       01  WS-EOF                PIC X VALUE "N".
       01  WS-DUE.
           05  WS-YYYY           PIC 9(4).
           05  WS-MM             PIC 99.
           05  WS-DD             PIC 99.
       01  WS-DUE-N REDEFINES WS-DUE PIC 9(8).
       01  WS-DUE-DDD            PIC 9(3).
       01  WS-PAID-YYYY          PIC 9(4).
       01  WS-PAID-DDD           PIC 9(3).
       01  WS-DAYS-LATE          PIC S9(3) SIGN LEADING SEPARATE.
       01  WS-WEEKDAY            PIC 9.
       01  WS-OPEN               PIC X.
       01  WS-Q                  PIC 9(4).
       01  WS-R                  PIC 9.
       01  I                     PIC 99.
       01  MONTH-LENGTHS         PIC X(24)
                                 VALUE "312831303130313130313031".
       01  FILLER REDEFINES MONTH-LENGTHS.
           05  ML-DAYS           PIC 99 OCCURS 12.
       01  DAYS-BEFORE           PIC X(36) VALUE
           "000031059090120151181212243273304334".
       01  FILLER REDEFINES DAYS-BEFORE.
           05  DB-DAYS           PIC 999 OCCURS 12.
      * KEEP UP TO DATE. LAST DONE FOR 2026.
       01  HOLIDAYS.
           05  FILLER            PIC X(48) VALUE
           "202501012025052620250704202509012025112720251225".
           05  FILLER            PIC X(48) VALUE
           "202601012026052520260703202609072026112620261225".
       01  FILLER REDEFINES HOLIDAYS.
           05  HO-DATE           PIC 9(8) OCCURS 12.
       PROCEDURE DIVISION.
       0000-MAIN.
           OPEN INPUT CASES
           PERFORM 1000-READ
           PERFORM UNTIL WS-EOF = "Y"
               PERFORM 2000-DUE-DATE
               PERFORM 3000-DAYS-LATE
               DISPLAY WS-DUE WS-DAYS-LATE
               PERFORM 1000-READ
           END-PERFORM
           CLOSE CASES
           STOP RUN.
       1000-READ.
           READ CASES
               AT END MOVE "Y" TO WS-EOF
           END-READ.
       2000-DUE-DATE.
           MOVE CS-BILLED-MM TO WS-MM
           MOVE CS-BILLED-DD TO WS-DD
           IF CS-BILLED-YY < 50
               COMPUTE WS-YYYY = 2000 + CS-BILLED-YY
           ELSE
               COMPUTE WS-YYYY = 1900 + CS-BILLED-YY
           END-IF
           PERFORM 2100-NEXT-DAY 21 TIMES
           MOVE "N" TO WS-OPEN
           PERFORM UNTIL WS-OPEN = "Y"
               PERFORM 2200-IS-IT-OPEN
               IF WS-OPEN = "N"
                   PERFORM 2100-NEXT-DAY
               END-IF
           END-PERFORM.
       2100-NEXT-DAY.
           PERFORM 2110-FEBRUARY
           ADD 1 TO WS-DD
           IF WS-DD > ML-DAYS(WS-MM)
               MOVE 1 TO WS-DD
               ADD 1 TO WS-MM
               IF WS-MM > 12
                   MOVE 1 TO WS-MM
                   ADD 1 TO WS-YYYY
               END-IF
           END-IF.
       2110-FEBRUARY.
           DIVIDE WS-YYYY BY 4 GIVING WS-Q REMAINDER WS-R
           IF WS-R = 0
               MOVE 29 TO ML-DAYS(2)
           ELSE
               MOVE 28 TO ML-DAYS(2)
           END-IF.
       2200-IS-IT-OPEN.
           MOVE "Y" TO WS-OPEN
           COMPUTE WS-WEEKDAY =
               FUNCTION MOD(FUNCTION INTEGER-OF-DATE(WS-DUE-N) 7)
           IF WS-WEEKDAY = 0 OR WS-WEEKDAY = 6
               MOVE "N" TO WS-OPEN
           END-IF
           PERFORM VARYING I FROM 1 BY 1 UNTIL I > 12
               IF HO-DATE(I) = WS-DUE-N
                   MOVE "N" TO WS-OPEN
               END-IF
           END-PERFORM.
       3000-DAYS-LATE.
           COMPUTE WS-DUE-DDD = DB-DAYS(WS-MM) + WS-DD
           DIVIDE WS-YYYY BY 4 GIVING WS-Q REMAINDER WS-R
           IF WS-R = 0 AND WS-MM > 2
               ADD 1 TO WS-DUE-DDD
           END-IF
           COMPUTE WS-PAID-YYYY = 2000 + CS-PAID-YY
           COMPUTE WS-PAID-DDD = DB-DAYS(CS-PAID-MM) + CS-PAID-DD
           DIVIDE WS-PAID-YYYY BY 4 GIVING WS-Q REMAINDER WS-R
           IF WS-R = 0 AND CS-PAID-MM > 2
               ADD 1 TO WS-PAID-DDD
           END-IF
           COMPUTE WS-DAYS-LATE = WS-PAID-DDD - WS-DUE-DDD
           IF WS-PAID-YYYY > WS-YYYY
               ADD 365 TO WS-DAYS-LATE
           END-IF.

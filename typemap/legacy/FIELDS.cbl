       IDENTIFICATION DIVISION.
       PROGRAM-ID. FIELDS.
      * WRITES ONE FIELD OF EACH KIND, THE WAY A MAINFRAME WOULD, TO
      * SEE WHAT'S REALLY STORED. COMPILE WITH -FSIGN=EBCDIC.
       ENVIRONMENT DIVISION.
       INPUT-OUTPUT SECTION.
       FILE-CONTROL.
           SELECT OUT-FILE ASSIGN TO "FIELDS"
               ORGANIZATION IS SEQUENTIAL.
       DATA DIVISION.
       FILE SECTION.
       FD  OUT-FILE.
       01  ALL-FIELDS.
           05  F-TEXT            PIC X(6).
           05  F-COUNT           PIC 9(5).
           05  F-ZONED           PIC S9(5)V99.
           05  F-SEPARATE        PIC S9(5)V99
                                 SIGN LEADING SEPARATE.
           05  F-PACKED          PIC S9(7)V99 COMP-3.
           05  F-PACKED-PLAIN    PIC 9(5) COMP-3.
           05  F-PACKED-EVEN     PIC S9(4) COMP-3.
           05  F-HALF            PIC S9(4) COMP.
           05  F-FULL            PIC S9(9) COMP.
           05  F-DOUBLE          PIC S9(18) COMP.
           05  F-TABLE           PIC 9(3) OCCURS 4 TIMES.
           05  F-EDITED          PIC $$,$$9.99.
           05  F-DATE            PIC 9(6).
           05  F-DATE-PARTS      REDEFINES F-DATE.
               10  F-YY          PIC 99.
               10  F-MM          PIC 99.
               10  F-DD          PIC 99.
       WORKING-STORAGE SECTION.
       01  WS-FROM.
           05  FILLER            PIC X(10) VALUE "0123456789".
           05  FILLER            PIC X(26)
               VALUE "ABCDEFGHIJKLMNOPQRSTUVWXYZ".
           05  FILLER            PIC X(5) VALUE " .,-$".
       01  WS-TO.
           05  FILLER            PIC X(10)
               VALUE X"F0F1F2F3F4F5F6F7F8F9".
           05  FILLER            PIC X(9) VALUE X"C1C2C3C4C5C6C7C8C9".
           05  FILLER            PIC X(9) VALUE X"D1D2D3D4D5D6D7D8D9".
           05  FILLER            PIC X(8) VALUE X"E2E3E4E5E6E7E8E9".
           05  FILLER            PIC X(5) VALUE X"404B6B605B".
       PROCEDURE DIVISION.
       0000-MAIN.
           MOVE "RUTH" TO F-TEXT.
           MOVE 123 TO F-COUNT.
           MOVE -123.45 TO F-ZONED F-SEPARATE F-PACKED.
           MOVE 123 TO F-PACKED-PLAIN.
           MOVE -123 TO F-PACKED-EVEN F-HALF F-FULL F-DOUBLE.
           MOVE 1 TO F-TABLE(1).
           MOVE 2 TO F-TABLE(2).
           MOVE 3 TO F-TABLE(3).
           MOVE 4 TO F-TABLE(4).
           MOVE 1234.5 TO F-EDITED.
           MOVE 261223 TO F-DATE.
           DISPLAY "F-TEXT " LENGTH OF F-TEXT.
           DISPLAY "F-COUNT " LENGTH OF F-COUNT.
           DISPLAY "F-ZONED " LENGTH OF F-ZONED.
           DISPLAY "F-SEPARATE " LENGTH OF F-SEPARATE.
           DISPLAY "F-PACKED " LENGTH OF F-PACKED.
           DISPLAY "F-PACKED-PLAIN " LENGTH OF F-PACKED-PLAIN.
           DISPLAY "F-PACKED-EVEN " LENGTH OF F-PACKED-EVEN.
           DISPLAY "F-HALF " LENGTH OF F-HALF.
           DISPLAY "F-FULL " LENGTH OF F-FULL.
           DISPLAY "F-DOUBLE " LENGTH OF F-DOUBLE.
           DISPLAY "F-TABLE " LENGTH OF F-TABLE(1).
           DISPLAY "F-EDITED " LENGTH OF F-EDITED.
           DISPLAY "F-DATE " LENGTH OF F-DATE.
           DISPLAY "ALL-FIELDS " LENGTH OF ALL-FIELDS.
      *    ONLY THE TEXT IS TRANSLATED, AS IN CUSTGEN.
           INSPECT ALL-FIELDS(1:26) CONVERTING WS-FROM TO WS-TO.
           INSPECT ALL-FIELDS(52:27) CONVERTING WS-FROM TO WS-TO.
           OPEN OUTPUT OUT-FILE.
           WRITE ALL-FIELDS.
           CLOSE OUT-FILE.
           STOP RUN.

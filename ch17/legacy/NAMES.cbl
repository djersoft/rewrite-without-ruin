       IDENTIFICATION DIVISION.
       PROGRAM-ID. NAMES.
      * WHAT COBOL DOES WITH SPACES, AND WITH TEXT THAT'S TOO LONG.
       DATA DIVISION.
       WORKING-STORAGE SECTION.
       01  WS-SHORT              PIC X(5)  VALUE "ANN".
       01  WS-LONG               PIC X(9)  VALUE "ANN".
       01  WS-SMALL              PIC X(6).
       01  WS-FIRST              PIC X(12) VALUE "MARY ANN".
       01  WS-LAST               PIC X(18) VALUE "SMITH".
       01  WS-LETTER             PIC X(20).
       PROCEDURE DIVISION.
           IF WS-SHORT = WS-LONG
               DISPLAY "THE SAME"
           ELSE
               DISPLAY "NOT THE SAME"
           END-IF
           MOVE "ANDERSON" TO WS-SMALL
           DISPLAY "[" WS-SMALL "]"
           STRING "DEAR " DELIMITED BY SIZE
               WS-FIRST DELIMITED BY SPACE
               " " DELIMITED BY SIZE
               WS-LAST DELIMITED BY SPACE
               INTO WS-LETTER
           DISPLAY "[" WS-LETTER "]"
           DISPLAY FUNCTION UPPER-CASE("René")
           STOP RUN.

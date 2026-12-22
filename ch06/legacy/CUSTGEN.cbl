       IDENTIFICATION DIVISION.
       PROGRAM-ID. CUSTGEN.
      * MAKES 2,000 INVENTED CUSTOMERS. CUSTMAST IS LAID OUT AS A
      * MAINFRAME WOULD WRITE IT. CUSTLIST HAS THE SAME VALUES AS
      * PLAIN TEXT, SO THAT ANOTHER PROGRAM'S READING OF CUSTMAST CAN
      * BE CHECKED. COMPILE WITH -FSIGN=EBCDIC.
       ENVIRONMENT DIVISION.
       INPUT-OUTPUT SECTION.
       FILE-CONTROL.
           SELECT CUST-FILE ASSIGN TO "CUSTMAST"
               ORGANIZATION IS SEQUENTIAL.
           SELECT LIST-FILE ASSIGN TO "CUSTLIST"
               ORGANIZATION IS LINE SEQUENTIAL.
       DATA DIVISION.
       FILE SECTION.
       FD  CUST-FILE.
           COPY "CUSTMAST.cpy".
       FD  LIST-FILE.
       01  LIST-REC.
           05  LS-ACCOUNT        PIC X(7).
           05  FILLER            PIC X.
           05  LS-TYPE           PIC X.
           05  FILLER            PIC X.
           05  LS-NAME           PIC X(30).
           05  FILLER            PIC X.
           05  LS-BALANCE        PIC -(7)9.99.
           05  FILLER            PIC X.
           05  LS-PAYMENT        PIC -(5)9.99.
           05  FILLER            PIC X.
           05  LS-METERS         PIC ---9.
           05  LS-USE            PIC -(6)9 OCCURS 4 TIMES.
       WORKING-STORAGE SECTION.
       01  WS-N                  PIC 9(5).
       01  WS-Q                  PIC 9.
       01  WS-WORK               PIC 9(12).
       01  WS-PICK               PIC 99.
       01  WS-LASTS.
           05  FILLER            PIC X(18) VALUE "O'BRIEN".
           05  FILLER            PIC X(18) VALUE "ANDERSON-WRIGHT".
           05  FILLER            PIC X(18) VALUE "NGUYEN".
           05  FILLER            PIC X(18) VALUE "GARCIA".
           05  FILLER            PIC X(18) VALUE "KOWALCZYK".
           05  FILLER            PIC X(18) VALUE "ST. CLAIR".
           05  FILLER            PIC X(18) VALUE "JACKSON".
       01  FILLER REDEFINES WS-LASTS.
           05  WS-LAST           PIC X(18) OCCURS 7 TIMES.
       01  WS-FIRSTS.
           05  FILLER            PIC X(12) VALUE "MARY".
           05  FILLER            PIC X(12) VALUE "RENE".
           05  FILLER            PIC X(12) VALUE "QUINN".
           05  FILLER            PIC X(12) VALUE "XAVIER".
           05  FILLER            PIC X(12) VALUE "FELIX".
       01  FILLER REDEFINES WS-FIRSTS.
           05  WS-FIRST          PIC X(12) OCCURS 5 TIMES.
       01  WS-FIRMS.
           05  FILLER            PIC X(30)
               VALUE "TALLOW CREEK HARDWARE & FEED".
           05  FILLER            PIC X(30) VALUE "WASH NOW! LAUNDRY".
           05  FILLER            PIC X(30) VALUE "MILL STREET BAKERY".
       01  FILLER REDEFINES WS-FIRMS.
           05  WS-FIRM           PIC X(30) OCCURS 3 TIMES.
       01  WS-FROM.
           05  FILLER            PIC X(10) VALUE "0123456789".
           05  FILLER            PIC X(26)
               VALUE "ABCDEFGHIJKLMNOPQRSTUVWXYZ".
           05  FILLER            PIC X(9) VALUE " .,&!'-{}".
           05  FILLER            PIC X VALUE X"C9".
       01  WS-TO.
           05  FILLER            PIC X(10)
               VALUE X"F0F1F2F3F4F5F6F7F8F9".
           05  FILLER            PIC X(9) VALUE X"C1C2C3C4C5C6C7C8C9".
           05  FILLER            PIC X(9) VALUE X"D1D2D3D4D5D6D7D8D9".
           05  FILLER            PIC X(8) VALUE X"E2E3E4E5E6E7E8E9".
           05  FILLER            PIC X(9) VALUE X"404B6B505A7D60C0D0".
           05  FILLER            PIC X VALUE X"71".
       PROCEDURE DIVISION.
       0000-MAIN.
      *    AN E WITH AN ACUTE ACCENT, WHICH IS X"C9" IN LATIN-1.
           MOVE X"C9" TO WS-FIRST(2)(4:1).
           OPEN OUTPUT CUST-FILE LIST-FILE.
           PERFORM 1000-CUSTOMER VARYING WS-N FROM 1 BY 1
               UNTIL WS-N > 2000.
           CLOSE CUST-FILE LIST-FILE.
           DISPLAY "RECORD LENGTH " LENGTH OF CUST-REC.
           STOP RUN.
       1000-CUSTOMER.
           MOVE SPACES TO LIST-REC.
           COMPUTE WS-WORK = 40000 + WS-N.
           MOVE WS-WORK(6:7) TO CM-ACCOUNT.
           IF FUNCTION MOD(WS-N, 8) = 0
               MOVE "B" TO CM-TYPE
               COMPUTE WS-PICK = FUNCTION MOD(WS-N / 8, 3) + 1
               MOVE WS-FIRM(WS-PICK) TO CM-NAME
           ELSE
               MOVE "P" TO CM-TYPE
               COMPUTE WS-PICK = FUNCTION MOD(WS-N, 7) + 1
               MOVE WS-LAST(WS-PICK) TO CM-LAST
               COMPUTE WS-PICK = FUNCTION MOD(WS-N, 5) + 1
               MOVE WS-FIRST(WS-PICK) TO CM-FIRST
           END-IF.
           COMPUTE CM-BALANCE =
               (FUNCTION MOD(WS-N * 7919, 40009) - 6000) / 100.
           COMPUTE CM-LAST-PAYMENT =
               (FUNCTION MOD(WS-N * 3571, 20011) - 400) / 100.
           COMPUTE CM-METERS = FUNCTION MOD(WS-N, 3) + 1.
           PERFORM VARYING WS-Q FROM 1 BY 1 UNTIL WS-Q > 4
               COMPUTE CM-QUARTER-USE(WS-Q) =
                   FUNCTION MOD(WS-N * WS-Q * 6421, 26003)
               MOVE CM-QUARTER-USE(WS-Q) TO LS-USE(WS-Q)
           END-PERFORM.
           MOVE CM-ACCOUNT TO LS-ACCOUNT.
           MOVE CM-TYPE TO LS-TYPE.
           MOVE CM-NAME TO LS-NAME.
           MOVE CM-BALANCE TO LS-BALANCE.
           MOVE CM-LAST-PAYMENT TO LS-PAYMENT.
           MOVE CM-METERS TO LS-METERS.
           WRITE LIST-REC.
      *    ONLY THE TEXT IS TRANSLATED. THE PACKED AND BINARY FIELDS
      *    MUST BE LEFT ALONE.
           INSPECT CUST-REC(1:38) CONVERTING WS-FROM TO WS-TO.
           INSPECT CUST-REC(44:7) CONVERTING WS-FROM TO WS-TO.
           WRITE CUST-REC.

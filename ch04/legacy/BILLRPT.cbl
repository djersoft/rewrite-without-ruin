       IDENTIFICATION DIVISION.
       PROGRAM-ID. BILLRPT.
      * PRINTS THE NIGHTLY BILL REPORT FROM THE BILLS FILE.
       ENVIRONMENT DIVISION.
       INPUT-OUTPUT SECTION.
       FILE-CONTROL.
           SELECT BILL-FILE ASSIGN TO "BILLS"
               ORGANIZATION IS LINE SEQUENTIAL.
           SELECT REPORT-FILE ASSIGN TO "REPORT"
               ORGANIZATION IS LINE SEQUENTIAL.
       DATA DIVISION.
       FILE SECTION.
       FD  BILL-FILE.
       01  BILL-REC.
           05  BL-ACCOUNT        PIC 9(7).
           05  BL-USAGE          PIC 9(6).
           05  BL-AMOUNT         PIC 9(7)V99.
       FD  REPORT-FILE.
       01  REPORT-REC            PIC X(60).
       WORKING-STORAGE SECTION.
       01  WS-EOF                PIC X VALUE "N".
       01  WS-TOTAL              PIC 9(9)V99 VALUE ZERO.
       01  WS-DATE               PIC X(8).
       01  WS-TIME               PIC X(8).
       01  WS-HEADER.
           05  FILLER            PIC X(18) VALUE "NIGHTLY BILLS RUN".
           05  HD-DATE           PIC X(4)/XX/XX.
           05  FILLER            PIC X VALUE SPACE.
           05  HD-TIME           PIC XX/XX/XX.
       01  WS-DETAIL.
           05  DT-ACCOUNT        PIC 9(7).
           05  DT-USAGE          PIC BBZZZ,ZZ9.
           05  DT-AMOUNT         PIC BB$$$,$$9.99.
       01  WS-FOOTER.
           05  FILLER            PIC X(12) VALUE "TOTAL".
           05  FT-TOTAL          PIC $$$,$$$,$$9.99.
       PROCEDURE DIVISION.
       0000-MAIN.
           OPEN INPUT BILL-FILE OUTPUT REPORT-FILE.
           ACCEPT WS-DATE FROM DATE YYYYMMDD.
           ACCEPT WS-TIME FROM TIME.
           MOVE WS-DATE TO HD-DATE.
           MOVE WS-TIME(1:6) TO HD-TIME.
           WRITE REPORT-REC FROM WS-HEADER.
           PERFORM 1000-READ-NEXT.
           PERFORM 2000-DETAIL UNTIL WS-EOF = "Y".
           MOVE WS-TOTAL TO FT-TOTAL.
           WRITE REPORT-REC FROM WS-FOOTER.
           CLOSE BILL-FILE REPORT-FILE.
           STOP RUN.
       1000-READ-NEXT.
           READ BILL-FILE
               AT END MOVE "Y" TO WS-EOF.
       2000-DETAIL.
           MOVE BL-ACCOUNT TO DT-ACCOUNT.
           MOVE BL-USAGE TO DT-USAGE.
           MOVE BL-AMOUNT TO DT-AMOUNT.
           ADD BL-AMOUNT TO WS-TOTAL.
           WRITE REPORT-REC FROM WS-DETAIL.
           PERFORM 1000-READ-NEXT.

      * CUSTOMER MASTER. ONE RECORD FOR EACH ACCOUNT.
       01  CUST-REC.
           05  CM-ACCOUNT        PIC X(7).
           05  CM-TYPE           PIC X.
           05  CM-NAME           PIC X(30).
           05  CM-PERSON         REDEFINES CM-NAME.
               10  CM-LAST       PIC X(18).
               10  CM-FIRST      PIC X(12).
           05  CM-BALANCE        PIC S9(7)V99 COMP-3.
           05  CM-LAST-PAYMENT   PIC S9(5)V99.
           05  CM-METERS         PIC S9(4) COMP.
           05  CM-QUARTER-USE    PIC S9(5) COMP-3 OCCURS 4 TIMES.

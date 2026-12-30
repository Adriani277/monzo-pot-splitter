# Monzo Pot Splitter

Automatically divides a person's income, when it lands in their Monzo account, into Monzo pots according to rules they control.

## Language

**Income Payment**:
An incoming payment to the **Main Account** that matches the configured sender and minimum amount, such as a salary from an employer, and should be split.
_Avoid_: Salary, transaction, deposit

**Main Account**:
The Monzo current account the **Income Payment** lands in and from which money moves into **Pots**.
_Avoid_: Current account, source account

**Pot**:
A Monzo pot that receives part of an **Income Payment**.
_Avoid_: Bucket, savings space

**Split Rule**:
An instruction to move either a fixed amount or a percentage of the **Income Payment** into one named **Pot**. Split Rules are applied in order.
_Avoid_: Allocation, instruction

**Leftover**:
The part of an **Income Payment** not claimed by any **Split Rule**; it stays in the **Main Account**.
_Avoid_: Remainder, surplus

**Dry Run**:
A mode in which the **Split Rules** are evaluated and reported but no money moves.
_Avoid_: Test mode, simulation

**Payment Cap**:
The largest **Income Payment** the service will split; anything above it is refused and reported.
_Avoid_: Limit, max

**Joint Account**:
A Monzo account shared with someone else, separate from the **Main Account**.

**Webhook Mode**:
The trigger mode where Monzo notifies the service of each new transaction as it happens.
_Avoid_: Push mode, real-time mode

**Schedule Mode**:
The trigger mode where the service checks recent transactions on a timer, at most once a day.
_Avoid_: Polling, cron mode

**Split**:
One application of all **Split Rules** to one **Income Payment**, recorded in history.
_Avoid_: Run, job, sweep

**Setup Date**:
The date the service was first set up; **Income Payments** before it are never split.
_Avoid_: Start date, cutoff

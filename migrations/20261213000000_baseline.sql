-- +goose Up
-- +goose StatementBegin
--
-- Name: pl_numeric; Type: COLLATION; Schema: public; Owner: -
--
CREATE COLLATION public.pl_numeric (provider = icu, locale = 'pl-u-kn');

--
-- Name: AccountStatus; Type: TYPE; Schema: public; Owner: -
--
CREATE TYPE public."AccountStatus" AS ENUM('PENDING', 'APPROVED', 'REJECTED');

--
-- Name: AuthMethod; Type: TYPE; Schema: public; Owner: -
--
CREATE TYPE public."AuthMethod" AS ENUM('CREDENTIALS', 'GOOGLE');

--
-- Name: UserRole; Type: TYPE; Schema: public; Owner: -
--
CREATE TYPE public."UserRole" AS ENUM('ADMIN', 'TENANT');

--
-- Name: UtilitySettlementLineKind; Type: TYPE; Schema: public; Owner: -
--
CREATE TYPE public."UtilitySettlementLineKind" AS ENUM('ADVANCE', 'CONSUMPTION');

--
-- Name: VoteChoice; Type: TYPE; Schema: public; Owner: -
--
CREATE TYPE public."VoteChoice" AS ENUM('FOR', 'AGAINST', 'ABSTAIN');

--
-- Name: VotingStatus; Type: TYPE; Schema: public; Owner: -
--
CREATE TYPE public."VotingStatus" AS ENUM('DRAFT', 'ACTIVE', 'CLOSED', 'ARCHIVED');

SET
  default_tablespace = '';

SET
  default_table_access_method = heap;

--
-- Name: AnnualCostSettlement; Type: TABLE; Schema: public; Owner: -
--
CREATE TABLE public."AnnualCostSettlement" (
  id text NOT NULL,
  "apartmentId" text NOT NULL,
  "periodFrom" timestamp(3) without time zone NOT NULL,
  "periodTo" timestamp(3) without time zone NOT NULL,
  "issuedOn" timestamp(3) without time zone NOT NULL,
  "printedOwner" text NOT NULL,
  "sourceFileName" text NOT NULL,
  "totalAmount" numeric(14, 4) NOT NULL,
  "createdAt" timestamp(3) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
  "updatedAt" timestamp(3) without time zone NOT NULL
);

--
-- Name: AnnualCostSettlementItem; Type: TABLE; Schema: public; Owner: -
--
CREATE TABLE public."AnnualCostSettlementItem" (
  id text NOT NULL,
  "lineNo" integer NOT NULL,
  "settlementId" text NOT NULL,
  title text NOT NULL,
  "basisDescription" text NOT NULL,
  "periodFrom" timestamp(3) without time zone NOT NULL,
  "periodTo" timestamp(3) without time zone NOT NULL,
  "communityAmount" numeric(14, 4) NOT NULL,
  "flatBasis" numeric(14, 4) NOT NULL,
  "communityBasis" numeric(14, 4) NOT NULL,
  coefficient numeric(7, 4) NOT NULL,
  amount numeric(14, 4) NOT NULL
);

--
-- Name: Apartment; Type: TABLE; Schema: public; Owner: -
--
CREATE TABLE public."Apartment" (
  id text NOT NULL,
  owner text COLLATE public.pl_numeric,
  address text COLLATE public.pl_numeric,
  building text COLLATE public.pl_numeric,
  number text NOT NULL COLLATE public.pl_numeric,
  "postalCode" text,
  city text,
  "shareNumerator" double precision,
  "shareDenominator" double precision,
  "isActive" boolean DEFAULT TRUE NOT NULL,
  "createdAt" timestamp(3) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
  "updatedAt" timestamp(3) without time zone NOT NULL,
  "homeownersAssociationId" text NOT NULL,
  "userId" text,
  email text,
  "externalApartmentId" text NOT NULL,
  "externalOwnerId" text NOT NULL,
  "shareRatio" double precision GENERATED ALWAYS AS (
    CASE
      WHEN ("shareDenominator" > (0)::double precision) THEN ("shareNumerator" / "shareDenominator")
      ELSE NULL::double precision
    END
  ) STORED,
  "validFrom" timestamp(3) without time zone,
  "validTo" timestamp(3) without time zone
);

--
-- Name: AppSettings; Type: TABLE; Schema: public; Owner: -
--
CREATE TABLE public."AppSettings" (
  id integer DEFAULT 1 NOT NULL,
  "tenantHistoryYearsBack" integer DEFAULT 2 NOT NULL,
  "updatedAt" timestamp(3) without time zone NOT NULL,
  "privacyPolicy" text,
  CONSTRAINT "AppSettings_privacyPolicy_length" CHECK ((char_length("privacyPolicy") <= 50000)),
  CONSTRAINT "AppSettings_singleton" CHECK ((id = 1)),
  CONSTRAINT "AppSettings_tenantHistoryYearsBack_range" CHECK (
    (
      ("tenantHistoryYearsBack" >= 0)
      AND ("tenantHistoryYearsBack" <= 20)
    )
  )
);

--
-- Name: Charge; Type: TABLE; Schema: public; Owner: -
--
CREATE TABLE public."Charge" (
  id text NOT NULL,
  "externalLineNo" integer NOT NULL,
  "apartmentId" text NOT NULL,
  "dateFrom" timestamp(3) without time zone NOT NULL,
  "dateTo" timestamp(3) without time zone NOT NULL,
  period text NOT NULL,
  description text NOT NULL,
  quantity numeric(14, 4) NOT NULL,
  unit text NOT NULL,
  "unitPrice" numeric(14, 4) NOT NULL,
  "totalAmount" numeric(14, 4) NOT NULL,
  "createdAt" timestamp(3) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
  "updatedAt" timestamp(3) without time zone NOT NULL
);

--
-- Name: ChargeNotification; Type: TABLE; Schema: public; Owner: -
--
CREATE TABLE public."ChargeNotification" (
  id text NOT NULL,
  "lineNo" integer NOT NULL,
  "apartmentId" text NOT NULL,
  description text NOT NULL,
  quantity numeric(14, 4) NOT NULL,
  unit text NOT NULL,
  "unitPrice" numeric(14, 4) NOT NULL,
  "totalAmount" numeric(14, 4) NOT NULL,
  "createdAt" timestamp(3) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
  "updatedAt" timestamp(3) without time zone NOT NULL
);

--
-- Name: CronRun; Type: TABLE; Schema: public; Owner: -
--
CREATE TABLE public."CronRun" (
  key text NOT NULL,
  "claimedAt" timestamp(3) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);

--
-- Name: EmailVerification; Type: TABLE; Schema: public; Owner: -
--
CREATE TABLE public."EmailVerification" (
  id text NOT NULL,
  "userId" text NOT NULL,
  code text NOT NULL,
  "expiresAt" timestamp(3) without time zone NOT NULL,
  verified boolean DEFAULT FALSE NOT NULL,
  "createdAt" timestamp(3) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
  "updatedAt" timestamp(3) without time zone NOT NULL
);

--
-- Name: HomeownersAssociation; Type: TABLE; Schema: public; Owner: -
--
CREATE TABLE public."HomeownersAssociation" (
  id text NOT NULL,
  "externalId" text NOT NULL,
  name text NOT NULL,
  "createdAt" timestamp(3) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
  "updatedAt" timestamp(3) without time zone NOT NULL,
  "apartmentsDataDate" timestamp(3) without time zone,
  "chargesDataDate" timestamp(3) without time zone,
  footer text,
  header text,
  "notificationsDataDate" timestamp(3) without time zone
);

--
-- Name: MeterReading; Type: TABLE; Schema: public; Owner: -
--
CREATE TABLE public."MeterReading" (
  id text NOT NULL,
  "lineNo" integer NOT NULL,
  "settlementId" text NOT NULL,
  device text NOT NULL,
  "serialNumber" text NOT NULL,
  label text NOT NULL,
  unit text NOT NULL,
  "startDate" timestamp(3) without time zone NOT NULL,
  "startValue" numeric(14, 3) NOT NULL,
  "endDate" timestamp(3) without time zone NOT NULL,
  "endValue" numeric(14, 3) NOT NULL,
  consumption numeric(14, 3) NOT NULL
);

--
-- Name: PasswordReset; Type: TABLE; Schema: public; Owner: -
--
CREATE TABLE public."PasswordReset" (
  id text NOT NULL,
  "userId" text NOT NULL,
  token text NOT NULL,
  "expiresAt" timestamp(3) without time zone NOT NULL,
  used boolean DEFAULT FALSE NOT NULL,
  "createdAt" timestamp(3) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
  "updatedAt" timestamp(3) without time zone NOT NULL
);

--
-- Name: Payment; Type: TABLE; Schema: public; Owner: -
--
CREATE TABLE public."Payment" (
  id text NOT NULL,
  "apartmentId" text NOT NULL,
  YEAR integer NOT NULL,
  "dateFrom" timestamp(3) without time zone NOT NULL,
  "dateTo" timestamp(3) without time zone NOT NULL,
  "openingBalance" numeric(14, 4) NOT NULL,
  "closingBalance" numeric(14, 4) NOT NULL,
  "januaryPayments" numeric(14, 4) DEFAULT 0 CONSTRAINT "Payment_january_not_null" NOT NULL,
  "februaryPayments" numeric(14, 4) DEFAULT 0 CONSTRAINT "Payment_february_not_null" NOT NULL,
  "marchPayments" numeric(14, 4) DEFAULT 0 CONSTRAINT "Payment_march_not_null" NOT NULL,
  "aprilPayments" numeric(14, 4) DEFAULT 0 CONSTRAINT "Payment_april_not_null" NOT NULL,
  "mayPayments" numeric(14, 4) DEFAULT 0 CONSTRAINT "Payment_may_not_null" NOT NULL,
  "junePayments" numeric(14, 4) DEFAULT 0 CONSTRAINT "Payment_june_not_null" NOT NULL,
  "julyPayments" numeric(14, 4) DEFAULT 0 CONSTRAINT "Payment_july_not_null" NOT NULL,
  "augustPayments" numeric(14, 4) DEFAULT 0 CONSTRAINT "Payment_august_not_null" NOT NULL,
  "septemberPayments" numeric(14, 4) DEFAULT 0 CONSTRAINT "Payment_september_not_null" NOT NULL,
  "octoberPayments" numeric(14, 4) DEFAULT 0 CONSTRAINT "Payment_october_not_null" NOT NULL,
  "novemberPayments" numeric(14, 4) DEFAULT 0 CONSTRAINT "Payment_november_not_null" NOT NULL,
  "decemberPayments" numeric(14, 4) DEFAULT 0 CONSTRAINT "Payment_december_not_null" NOT NULL,
  "createdAt" timestamp(3) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
  "updatedAt" timestamp(3) without time zone NOT NULL,
  "januaryCharges" numeric(14, 4) DEFAULT 0 NOT NULL,
  "februaryCharges" numeric(14, 4) DEFAULT 0 NOT NULL,
  "marchCharges" numeric(14, 4) DEFAULT 0 NOT NULL,
  "aprilCharges" numeric(14, 4) DEFAULT 0 NOT NULL,
  "mayCharges" numeric(14, 4) DEFAULT 0 NOT NULL,
  "juneCharges" numeric(14, 4) DEFAULT 0 NOT NULL,
  "julyCharges" numeric(14, 4) DEFAULT 0 NOT NULL,
  "augustCharges" numeric(14, 4) DEFAULT 0 NOT NULL,
  "septemberCharges" numeric(14, 4) DEFAULT 0 NOT NULL,
  "octoberCharges" numeric(14, 4) DEFAULT 0 NOT NULL,
  "novemberCharges" numeric(14, 4) DEFAULT 0 NOT NULL,
  "decemberCharges" numeric(14, 4) DEFAULT 0 NOT NULL,
  "openingDebt" numeric(14, 4) DEFAULT 0 NOT NULL,
  "openingSurplus" numeric(14, 4) DEFAULT 0 NOT NULL
);

--
-- Name: User; Type: TABLE; Schema: public; Owner: -
--
CREATE TABLE public."User" (
  id text NOT NULL,
  email text NOT NULL,
  password text,
  name text COLLATE public.pl_numeric,
  role public."UserRole" DEFAULT 'TENANT'::public."UserRole" NOT NULL,
  status public."AccountStatus" DEFAULT 'PENDING'::public."AccountStatus" NOT NULL,
  "createdAt" timestamp(3) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
  "updatedAt" timestamp(3) without time zone NOT NULL,
  "emailVerified" boolean DEFAULT FALSE NOT NULL,
  "authMethod" public."AuthMethod" DEFAULT 'CREDENTIALS'::public."AuthMethod",
  "mustChangePassword" boolean DEFAULT FALSE NOT NULL,
  CONSTRAINT "User_email_normalized_check" CHECK ((email = lower(btrim(email))))
);

--
-- Name: UtilitySettlement; Type: TABLE; Schema: public; Owner: -
--
CREATE TABLE public."UtilitySettlement" (
  id text NOT NULL,
  "apartmentId" text NOT NULL,
  "periodFrom" timestamp(3) without time zone NOT NULL,
  "periodTo" timestamp(3) without time zone NOT NULL,
  "issuedOn" timestamp(3) without time zone NOT NULL,
  "printedOwner" text NOT NULL,
  "sourceFileName" text NOT NULL,
  "totalAmount" numeric(14, 4) NOT NULL,
  "createdAt" timestamp(3) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
  "updatedAt" timestamp(3) without time zone NOT NULL
);

--
-- Name: UtilitySettlementLine; Type: TABLE; Schema: public; Owner: -
--
CREATE TABLE public."UtilitySettlementLine" (
  id text NOT NULL,
  "lineNo" integer NOT NULL,
  "settlementId" text NOT NULL,
  kind public."UtilitySettlementLineKind" NOT NULL,
  description text NOT NULL,
  "dateFrom" timestamp(3) without time zone NOT NULL,
  "dateTo" timestamp(3) without time zone NOT NULL,
  quantity numeric(14, 6) NOT NULL,
  "unitPrice" numeric(14, 4) NOT NULL,
  amount numeric(14, 4) NOT NULL
);

--
-- Name: UtilitySettlementSummary; Type: TABLE; Schema: public; Owner: -
--
CREATE TABLE public."UtilitySettlementSummary" (
  id text NOT NULL,
  "lineNo" integer NOT NULL,
  "settlementId" text NOT NULL,
  code text NOT NULL,
  consumption numeric(14, 6) NOT NULL,
  "advanceQuantity" numeric(14, 6) NOT NULL,
  difference numeric(14, 6) NOT NULL,
  amount numeric(14, 4) NOT NULL
);

--
-- Name: Voting; Type: TABLE; Schema: public; Owner: -
--
CREATE TABLE public."Voting" (
  id text NOT NULL,
  "hoaId" text NOT NULL,
  title text NOT NULL,
  description text,
  status public."VotingStatus" DEFAULT 'DRAFT'::public."VotingStatus" NOT NULL,
  "endsAt" timestamp(3) without time zone,
  "allowAbstain" boolean DEFAULT TRUE NOT NULL,
  "createdAt" timestamp(3) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
  "updatedAt" timestamp(3) without time zone NOT NULL,
  CONSTRAINT "Voting_description_length" CHECK ((char_length(description) <= 5000)),
  CONSTRAINT "Voting_title_length" CHECK (
    (
      (char_length(title) >= 1)
      AND (char_length(title) <= 200)
    )
  )
);

--
-- Name: VotingBallot; Type: TABLE; Schema: public; Owner: -
--
CREATE TABLE public."VotingBallot" (
  id text NOT NULL,
  "votingId" text NOT NULL,
  "apartmentId" text NOT NULL,
  "userId" text,
  "createdAt" timestamp(3) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);

--
-- Name: VotingConfirmation; Type: TABLE; Schema: public; Owner: -
--
CREATE TABLE public."VotingConfirmation" (
  id text NOT NULL,
  "votingId" text NOT NULL,
  "userId" text NOT NULL,
  "tokenHash" text NOT NULL,
  answers jsonb NOT NULL,
  "expiresAt" timestamp(3) without time zone NOT NULL,
  "createdAt" timestamp(3) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);

--
-- Name: VotingQuestion; Type: TABLE; Schema: public; Owner: -
--
CREATE TABLE public."VotingQuestion" (
  id text NOT NULL,
  "votingId" text NOT NULL,
  "position" integer NOT NULL,
  text text NOT NULL,
  CONSTRAINT "VotingQuestion_position_check" CHECK (("position" >= 0)),
  CONSTRAINT "VotingQuestion_text_length" CHECK (
    (
      (char_length(text) >= 1)
      AND (char_length(text) <= 1000)
    )
  )
);

--
-- Name: VotingVote; Type: TABLE; Schema: public; Owner: -
--
CREATE TABLE public."VotingVote" (
  id text NOT NULL,
  "ballotId" text NOT NULL,
  "questionId" text NOT NULL,
  choice public."VoteChoice" NOT NULL
);

--
-- Name: AnnualCostSettlementItem AnnualCostSettlementItem_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."AnnualCostSettlementItem"
ADD CONSTRAINT "AnnualCostSettlementItem_pkey" PRIMARY KEY (id);

--
-- Name: AnnualCostSettlement AnnualCostSettlement_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."AnnualCostSettlement"
ADD CONSTRAINT "AnnualCostSettlement_pkey" PRIMARY KEY (id);

--
-- Name: Apartment Apartment_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."Apartment"
ADD CONSTRAINT "Apartment_pkey" PRIMARY KEY (id);

--
-- Name: AppSettings AppSettings_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."AppSettings"
ADD CONSTRAINT "AppSettings_pkey" PRIMARY KEY (id);

--
-- Name: ChargeNotification ChargeNotification_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."ChargeNotification"
ADD CONSTRAINT "ChargeNotification_pkey" PRIMARY KEY (id);

--
-- Name: Charge Charge_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."Charge"
ADD CONSTRAINT "Charge_pkey" PRIMARY KEY (id);

--
-- Name: CronRun CronRun_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."CronRun"
ADD CONSTRAINT "CronRun_pkey" PRIMARY KEY (key);

--
-- Name: EmailVerification EmailVerification_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."EmailVerification"
ADD CONSTRAINT "EmailVerification_pkey" PRIMARY KEY (id);

--
-- Name: HomeownersAssociation HomeownersAssociation_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."HomeownersAssociation"
ADD CONSTRAINT "HomeownersAssociation_pkey" PRIMARY KEY (id);

--
-- Name: MeterReading MeterReading_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."MeterReading"
ADD CONSTRAINT "MeterReading_pkey" PRIMARY KEY (id);

--
-- Name: PasswordReset PasswordReset_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."PasswordReset"
ADD CONSTRAINT "PasswordReset_pkey" PRIMARY KEY (id);

--
-- Name: Payment Payment_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."Payment"
ADD CONSTRAINT "Payment_pkey" PRIMARY KEY (id);

--
-- Name: User User_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."User"
ADD CONSTRAINT "User_pkey" PRIMARY KEY (id);

--
-- Name: UtilitySettlementLine UtilitySettlementLine_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."UtilitySettlementLine"
ADD CONSTRAINT "UtilitySettlementLine_pkey" PRIMARY KEY (id);

--
-- Name: UtilitySettlementSummary UtilitySettlementSummary_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."UtilitySettlementSummary"
ADD CONSTRAINT "UtilitySettlementSummary_pkey" PRIMARY KEY (id);

--
-- Name: UtilitySettlement UtilitySettlement_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."UtilitySettlement"
ADD CONSTRAINT "UtilitySettlement_pkey" PRIMARY KEY (id);

--
-- Name: VotingBallot VotingBallot_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."VotingBallot"
ADD CONSTRAINT "VotingBallot_pkey" PRIMARY KEY (id);

--
-- Name: VotingConfirmation VotingConfirmation_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."VotingConfirmation"
ADD CONSTRAINT "VotingConfirmation_pkey" PRIMARY KEY (id);

--
-- Name: VotingQuestion VotingQuestion_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."VotingQuestion"
ADD CONSTRAINT "VotingQuestion_pkey" PRIMARY KEY (id);

--
-- Name: VotingVote VotingVote_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."VotingVote"
ADD CONSTRAINT "VotingVote_pkey" PRIMARY KEY (id);

--
-- Name: Voting Voting_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."Voting"
ADD CONSTRAINT "Voting_pkey" PRIMARY KEY (id);

--
-- Name: AnnualCostSettlementItem_settlementId_lineNo_key; Type: INDEX; Schema: public; Owner: -
--
CREATE UNIQUE INDEX "AnnualCostSettlementItem_settlementId_lineNo_key" ON public."AnnualCostSettlementItem" USING btree ("settlementId", "lineNo");

--
-- Name: AnnualCostSettlement_apartmentId_periodFrom_periodTo_key; Type: INDEX; Schema: public; Owner: -
--
CREATE UNIQUE INDEX "AnnualCostSettlement_apartmentId_periodFrom_periodTo_key" ON public."AnnualCostSettlement" USING btree ("apartmentId", "periodFrom", "periodTo");

--
-- Name: Apartment_externalApartmentId_idx; Type: INDEX; Schema: public; Owner: -
--
CREATE INDEX "Apartment_externalApartmentId_idx" ON public."Apartment" USING btree ("externalApartmentId");

--
-- Name: Apartment_externalOwnerId_externalApartmentId_key; Type: INDEX; Schema: public; Owner: -
--
CREATE UNIQUE INDEX "Apartment_externalOwnerId_externalApartmentId_key" ON public."Apartment" USING btree ("externalOwnerId", "externalApartmentId");

--
-- Name: Apartment_externalOwnerId_idx; Type: INDEX; Schema: public; Owner: -
--
CREATE INDEX "Apartment_externalOwnerId_idx" ON public."Apartment" USING btree ("externalOwnerId");

--
-- Name: Apartment_homeownersAssociationId_idx; Type: INDEX; Schema: public; Owner: -
--
CREATE INDEX "Apartment_homeownersAssociationId_idx" ON public."Apartment" USING btree ("homeownersAssociationId");

--
-- Name: Apartment_isActive_idx; Type: INDEX; Schema: public; Owner: -
--
CREATE INDEX "Apartment_isActive_idx" ON public."Apartment" USING btree ("isActive");

--
-- Name: Apartment_userId_idx; Type: INDEX; Schema: public; Owner: -
--
CREATE INDEX "Apartment_userId_idx" ON public."Apartment" USING btree ("userId");

--
-- Name: ChargeNotification_apartmentId_idx; Type: INDEX; Schema: public; Owner: -
--
CREATE INDEX "ChargeNotification_apartmentId_idx" ON public."ChargeNotification" USING btree ("apartmentId");

--
-- Name: ChargeNotification_apartmentId_lineNo_key; Type: INDEX; Schema: public; Owner: -
--
CREATE UNIQUE INDEX "ChargeNotification_apartmentId_lineNo_key" ON public."ChargeNotification" USING btree ("apartmentId", "lineNo");

--
-- Name: Charge_apartmentId_idx; Type: INDEX; Schema: public; Owner: -
--
CREATE INDEX "Charge_apartmentId_idx" ON public."Charge" USING btree ("apartmentId");

--
-- Name: Charge_apartmentId_period_externalLineNo_key; Type: INDEX; Schema: public; Owner: -
--
CREATE UNIQUE INDEX "Charge_apartmentId_period_externalLineNo_key" ON public."Charge" USING btree ("apartmentId", period, "externalLineNo");

--
-- Name: Charge_dateFrom_idx; Type: INDEX; Schema: public; Owner: -
--
CREATE INDEX "Charge_dateFrom_idx" ON public."Charge" USING btree ("dateFrom");

--
-- Name: Charge_period_idx; Type: INDEX; Schema: public; Owner: -
--
CREATE INDEX "Charge_period_idx" ON public."Charge" USING btree (period);

--
-- Name: Charge_period_updatedAt_idx; Type: INDEX; Schema: public; Owner: -
--
CREATE INDEX "Charge_period_updatedAt_idx" ON public."Charge" USING btree (period, "updatedAt");

--
-- Name: Charge_apartmentId_period_idx; Type: INDEX; Schema: public; Owner: -
--
CREATE INDEX "Charge_apartmentId_period_idx" ON public."Charge" USING btree ("apartmentId", period);

--
-- Name: Charge_updatedAt_idx; Type: INDEX; Schema: public; Owner: -
--
CREATE INDEX "Charge_updatedAt_idx" ON public."Charge" USING btree ("updatedAt");

--
-- Name: CronRun_claimedAt_idx; Type: INDEX; Schema: public; Owner: -
--
CREATE INDEX "CronRun_claimedAt_idx" ON public."CronRun" USING btree ("claimedAt");

--
-- Name: EmailVerification_code_idx; Type: INDEX; Schema: public; Owner: -
--
CREATE INDEX "EmailVerification_code_idx" ON public."EmailVerification" USING btree (code);

--
-- Name: EmailVerification_code_key; Type: INDEX; Schema: public; Owner: -
--
CREATE UNIQUE INDEX "EmailVerification_code_key" ON public."EmailVerification" USING btree (code);

--
-- Name: EmailVerification_expiresAt_idx; Type: INDEX; Schema: public; Owner: -
--
CREATE INDEX "EmailVerification_expiresAt_idx" ON public."EmailVerification" USING btree ("expiresAt");

--
-- Name: EmailVerification_userId_idx; Type: INDEX; Schema: public; Owner: -
--
CREATE INDEX "EmailVerification_userId_idx" ON public."EmailVerification" USING btree ("userId");

--
-- Name: HomeownersAssociation_externalId_idx; Type: INDEX; Schema: public; Owner: -
--
CREATE INDEX "HomeownersAssociation_externalId_idx" ON public."HomeownersAssociation" USING btree ("externalId");

--
-- Name: HomeownersAssociation_externalId_key; Type: INDEX; Schema: public; Owner: -
--
CREATE UNIQUE INDEX "HomeownersAssociation_externalId_key" ON public."HomeownersAssociation" USING btree ("externalId");

--
-- Name: MeterReading_serialNumber_idx; Type: INDEX; Schema: public; Owner: -
--
CREATE INDEX "MeterReading_serialNumber_idx" ON public."MeterReading" USING btree ("serialNumber");

--
-- Name: MeterReading_settlementId_lineNo_key; Type: INDEX; Schema: public; Owner: -
--
CREATE UNIQUE INDEX "MeterReading_settlementId_lineNo_key" ON public."MeterReading" USING btree ("settlementId", "lineNo");

--
-- Name: PasswordReset_expiresAt_idx; Type: INDEX; Schema: public; Owner: -
--
CREATE INDEX "PasswordReset_expiresAt_idx" ON public."PasswordReset" USING btree ("expiresAt");

--
-- Name: PasswordReset_token_idx; Type: INDEX; Schema: public; Owner: -
--
CREATE INDEX "PasswordReset_token_idx" ON public."PasswordReset" USING btree (token);

--
-- Name: PasswordReset_token_key; Type: INDEX; Schema: public; Owner: -
--
CREATE UNIQUE INDEX "PasswordReset_token_key" ON public."PasswordReset" USING btree (token);

--
-- Name: PasswordReset_userId_idx; Type: INDEX; Schema: public; Owner: -
--
CREATE INDEX "PasswordReset_userId_idx" ON public."PasswordReset" USING btree ("userId");

--
-- Name: Payment_apartmentId_idx; Type: INDEX; Schema: public; Owner: -
--
CREATE INDEX "Payment_apartmentId_idx" ON public."Payment" USING btree ("apartmentId");

--
-- Name: Payment_apartmentId_year_key; Type: INDEX; Schema: public; Owner: -
--
CREATE UNIQUE INDEX "Payment_apartmentId_year_key" ON public."Payment" USING btree ("apartmentId", YEAR);

--
-- Name: Payment_year_idx; Type: INDEX; Schema: public; Owner: -
--
CREATE INDEX "Payment_year_idx" ON public."Payment" USING btree (YEAR);

--
-- Name: User_emailVerified_idx; Type: INDEX; Schema: public; Owner: -
--
CREATE INDEX "User_emailVerified_idx" ON public."User" USING btree ("emailVerified");

--
-- Name: User_email_idx; Type: INDEX; Schema: public; Owner: -
--
CREATE INDEX "User_email_idx" ON public."User" USING btree (email);

--
-- Name: User_email_key; Type: INDEX; Schema: public; Owner: -
--
CREATE UNIQUE INDEX "User_email_key" ON public."User" USING btree (email);

--
-- Name: User_role_idx; Type: INDEX; Schema: public; Owner: -
--
CREATE INDEX "User_role_idx" ON public."User" USING btree (role);

--
-- Name: User_status_idx; Type: INDEX; Schema: public; Owner: -
--
CREATE INDEX "User_status_idx" ON public."User" USING btree (status);

--
-- Name: UtilitySettlementLine_settlementId_lineNo_key; Type: INDEX; Schema: public; Owner: -
--
CREATE UNIQUE INDEX "UtilitySettlementLine_settlementId_lineNo_key" ON public."UtilitySettlementLine" USING btree ("settlementId", "lineNo");

--
-- Name: UtilitySettlementSummary_settlementId_lineNo_key; Type: INDEX; Schema: public; Owner: -
--
CREATE UNIQUE INDEX "UtilitySettlementSummary_settlementId_lineNo_key" ON public."UtilitySettlementSummary" USING btree ("settlementId", "lineNo");

--
-- Name: UtilitySettlement_apartmentId_periodFrom_periodTo_key; Type: INDEX; Schema: public; Owner: -
--
CREATE UNIQUE INDEX "UtilitySettlement_apartmentId_periodFrom_periodTo_key" ON public."UtilitySettlement" USING btree ("apartmentId", "periodFrom", "periodTo");

--
-- Name: VotingBallot_userId_idx; Type: INDEX; Schema: public; Owner: -
--
CREATE INDEX "VotingBallot_userId_idx" ON public."VotingBallot" USING btree ("userId");

--
-- Name: VotingBallot_votingId_apartmentId_key; Type: INDEX; Schema: public; Owner: -
--
CREATE UNIQUE INDEX "VotingBallot_votingId_apartmentId_key" ON public."VotingBallot" USING btree ("votingId", "apartmentId");

--
-- Name: VotingConfirmation_expiresAt_idx; Type: INDEX; Schema: public; Owner: -
--
CREATE INDEX "VotingConfirmation_expiresAt_idx" ON public."VotingConfirmation" USING btree ("expiresAt");

--
-- Name: VotingConfirmation_tokenHash_key; Type: INDEX; Schema: public; Owner: -
--
CREATE UNIQUE INDEX "VotingConfirmation_tokenHash_key" ON public."VotingConfirmation" USING btree ("tokenHash");

--
-- Name: VotingConfirmation_votingId_userId_key; Type: INDEX; Schema: public; Owner: -
--
CREATE UNIQUE INDEX "VotingConfirmation_votingId_userId_key" ON public."VotingConfirmation" USING btree ("votingId", "userId");

--
-- Name: VotingQuestion_votingId_position_key; Type: INDEX; Schema: public; Owner: -
--
CREATE UNIQUE INDEX "VotingQuestion_votingId_position_key" ON public."VotingQuestion" USING btree ("votingId", "position");

--
-- Name: VotingVote_ballotId_questionId_key; Type: INDEX; Schema: public; Owner: -
--
CREATE UNIQUE INDEX "VotingVote_ballotId_questionId_key" ON public."VotingVote" USING btree ("ballotId", "questionId");

--
-- Name: VotingVote_questionId_choice_idx; Type: INDEX; Schema: public; Owner: -
--
CREATE INDEX "VotingVote_questionId_choice_idx" ON public."VotingVote" USING btree ("questionId", choice);

--
-- Name: Voting_hoaId_idx; Type: INDEX; Schema: public; Owner: -
--
CREATE INDEX "Voting_hoaId_idx" ON public."Voting" USING btree ("hoaId");

--
-- Name: Voting_status_idx; Type: INDEX; Schema: public; Owner: -
--
CREATE INDEX "Voting_status_idx" ON public."Voting" USING btree (status);

--
-- Name: AnnualCostSettlementItem AnnualCostSettlementItem_settlementId_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."AnnualCostSettlementItem"
ADD CONSTRAINT "AnnualCostSettlementItem_settlementId_fkey" FOREIGN KEY ("settlementId") REFERENCES public."AnnualCostSettlement" (id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: AnnualCostSettlement AnnualCostSettlement_apartmentId_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."AnnualCostSettlement"
ADD CONSTRAINT "AnnualCostSettlement_apartmentId_fkey" FOREIGN KEY ("apartmentId") REFERENCES public."Apartment" (id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: Apartment Apartment_homeownersAssociationId_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."Apartment"
ADD CONSTRAINT "Apartment_homeownersAssociationId_fkey" FOREIGN KEY ("homeownersAssociationId") REFERENCES public."HomeownersAssociation" (id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: Apartment Apartment_userId_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."Apartment"
ADD CONSTRAINT "Apartment_userId_fkey" FOREIGN KEY ("userId") REFERENCES public."User" (id) ON UPDATE CASCADE ON DELETE SET NULL;

--
-- Name: ChargeNotification ChargeNotification_apartmentId_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."ChargeNotification"
ADD CONSTRAINT "ChargeNotification_apartmentId_fkey" FOREIGN KEY ("apartmentId") REFERENCES public."Apartment" (id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: Charge Charge_apartmentId_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."Charge"
ADD CONSTRAINT "Charge_apartmentId_fkey" FOREIGN KEY ("apartmentId") REFERENCES public."Apartment" (id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: EmailVerification EmailVerification_userId_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."EmailVerification"
ADD CONSTRAINT "EmailVerification_userId_fkey" FOREIGN KEY ("userId") REFERENCES public."User" (id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: MeterReading MeterReading_settlementId_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."MeterReading"
ADD CONSTRAINT "MeterReading_settlementId_fkey" FOREIGN KEY ("settlementId") REFERENCES public."UtilitySettlement" (id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: PasswordReset PasswordReset_userId_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."PasswordReset"
ADD CONSTRAINT "PasswordReset_userId_fkey" FOREIGN KEY ("userId") REFERENCES public."User" (id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: Payment Payment_apartmentId_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."Payment"
ADD CONSTRAINT "Payment_apartmentId_fkey" FOREIGN KEY ("apartmentId") REFERENCES public."Apartment" (id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: UtilitySettlementLine UtilitySettlementLine_settlementId_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."UtilitySettlementLine"
ADD CONSTRAINT "UtilitySettlementLine_settlementId_fkey" FOREIGN KEY ("settlementId") REFERENCES public."UtilitySettlement" (id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: UtilitySettlementSummary UtilitySettlementSummary_settlementId_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."UtilitySettlementSummary"
ADD CONSTRAINT "UtilitySettlementSummary_settlementId_fkey" FOREIGN KEY ("settlementId") REFERENCES public."UtilitySettlement" (id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: UtilitySettlement UtilitySettlement_apartmentId_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."UtilitySettlement"
ADD CONSTRAINT "UtilitySettlement_apartmentId_fkey" FOREIGN KEY ("apartmentId") REFERENCES public."Apartment" (id) ON UPDATE CASCADE ON DELETE RESTRICT;

--
-- Name: VotingBallot VotingBallot_apartmentId_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."VotingBallot"
ADD CONSTRAINT "VotingBallot_apartmentId_fkey" FOREIGN KEY ("apartmentId") REFERENCES public."Apartment" (id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: VotingBallot VotingBallot_userId_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."VotingBallot"
ADD CONSTRAINT "VotingBallot_userId_fkey" FOREIGN KEY ("userId") REFERENCES public."User" (id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: VotingBallot VotingBallot_votingId_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."VotingBallot"
ADD CONSTRAINT "VotingBallot_votingId_fkey" FOREIGN KEY ("votingId") REFERENCES public."Voting" (id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: VotingConfirmation VotingConfirmation_userId_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."VotingConfirmation"
ADD CONSTRAINT "VotingConfirmation_userId_fkey" FOREIGN KEY ("userId") REFERENCES public."User" (id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: VotingConfirmation VotingConfirmation_votingId_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."VotingConfirmation"
ADD CONSTRAINT "VotingConfirmation_votingId_fkey" FOREIGN KEY ("votingId") REFERENCES public."Voting" (id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: VotingQuestion VotingQuestion_votingId_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."VotingQuestion"
ADD CONSTRAINT "VotingQuestion_votingId_fkey" FOREIGN KEY ("votingId") REFERENCES public."Voting" (id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: VotingVote VotingVote_ballotId_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."VotingVote"
ADD CONSTRAINT "VotingVote_ballotId_fkey" FOREIGN KEY ("ballotId") REFERENCES public."VotingBallot" (id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: VotingVote VotingVote_questionId_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."VotingVote"
ADD CONSTRAINT "VotingVote_questionId_fkey" FOREIGN KEY ("questionId") REFERENCES public."VotingQuestion" (id) ON UPDATE CASCADE ON DELETE CASCADE;

--
-- Name: Voting Voting_hoaId_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--
ALTER TABLE ONLY public."Voting"
ADD CONSTRAINT "Voting_hoaId_fkey" FOREIGN KEY ("hoaId") REFERENCES public."HomeownersAssociation" (id) ON UPDATE CASCADE ON DELETE CASCADE;

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP SCHEMA public CASCADE;

CREATE SCHEMA public;

-- +goose StatementEnd

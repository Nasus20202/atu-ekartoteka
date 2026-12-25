-- +goose Up
-- +goose StatementBegin
--
-- Name: TotpStatus; Type: TYPE; Schema: public; Owner: -
--
CREATE TYPE public."TotpStatus" AS ENUM('DISABLED', 'PENDING', 'ENABLED');

--
-- Name: User totpStatus; Type: COLUMN; Schema: public; Owner: -
--
ALTER TABLE public."User"
ADD COLUMN "totpStatus" public."TotpStatus" DEFAULT 'DISABLED'::public."TotpStatus" NOT NULL,
ADD COLUMN "totpSecret" text;

--
-- Name: RecoveryCode; Type: TABLE; Schema: public; Owner: -
--
CREATE TABLE public."RecoveryCode" (
  id text NOT NULL,
  "userId" text NOT NULL,
  "codeHash" text NOT NULL,
  used boolean DEFAULT FALSE NOT NULL,
  "createdAt" timestamp(3) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
  "updatedAt" timestamp(3) without time zone NOT NULL,
  CONSTRAINT "RecoveryCode_pkey" PRIMARY KEY (id),
  CONSTRAINT "RecoveryCode_userId_fkey" FOREIGN KEY ("userId") REFERENCES public."User" (id) ON UPDATE CASCADE ON DELETE CASCADE
);

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS public."RecoveryCode";

ALTER TABLE public."User"
DROP COLUMN IF EXISTS "totpSecret",
DROP COLUMN IF EXISTS "totpStatus";

DROP TYPE IF EXISTS public."TotpStatus";

-- +goose StatementEnd

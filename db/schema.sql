-- GENERATED FILE: produced by make schema from all migrations in db/migrations.
-- Do not edit manually.

--
-- PostgreSQL database dump
--






--
-- Name: conversation_rule_violation; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.conversation_rule_violation (
    id integer NOT NULL,
    frozen_policy_id integer NOT NULL,
    rule_index integer NOT NULL,
    conversation_id integer NOT NULL,
    description text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: conversation_rule_violation_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.conversation_rule_violation_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: conversation_rule_violation_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--



--
-- Name: conversations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.conversations (
    id integer NOT NULL,
    app character varying(255) NOT NULL,
    latest_message_sha256 bytea NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    latest_message_id bigint NOT NULL
);


--
-- Name: conversations_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.conversations_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: conversations_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--



--
-- Name: copilot_runtime_tokens; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.copilot_runtime_tokens (
    id smallint DEFAULT 1 NOT NULL,
    runtime_token text NOT NULL,
    base_url text NOT NULL,
    source text NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT copilot_runtime_tokens_id_check CHECK ((id = 1))
);


--
-- Name: frozen_policy; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.frozen_policy (
    id integer NOT NULL,
    policy_name character varying(255) NOT NULL,
    content jsonb NOT NULL,
    sha256 bytea NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: frozen_policy_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.frozen_policy_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: frozen_policy_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--



--
-- Name: message_rule_violation; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.message_rule_violation (
    id integer NOT NULL,
    frozen_policy_id integer NOT NULL,
    rule_index integer NOT NULL,
    message_sha256 bytea NOT NULL,
    description text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    message_id bigint NOT NULL
);


--
-- Name: message_rule_violation_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.message_rule_violation_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: message_rule_violation_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--



--
-- Name: messages; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.messages (
    sha256 bytea NOT NULL,
    app character varying(255) NOT NULL,
    sent_at timestamp with time zone NOT NULL,
    content jsonb NOT NULL,
    parent_sha256 bytea,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    id bigint NOT NULL,
    parent_id bigint
);


--
-- Name: messages_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.messages_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: messages_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--



--
-- Name: policies; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.policies (
    id integer NOT NULL,
    name character varying(255) NOT NULL,
    content jsonb NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: policies_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.policies_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: policies_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--



--
-- Name: responses; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.responses (
    id integer NOT NULL,
    app character varying(255) NOT NULL,
    context jsonb NOT NULL,
    message jsonb NOT NULL,
    sent_at timestamp with time zone NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: responses_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.responses_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: responses_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--



--
-- Name: schema_migrations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.schema_migrations (
    version bigint NOT NULL,
    dirty boolean NOT NULL
);


--
-- Name: tool_calls; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.tool_calls (
    id integer NOT NULL,
    app character varying(255) NOT NULL,
    name character varying(255) NOT NULL,
    description text,
    params jsonb NOT NULL,
    args jsonb NOT NULL,
    result text,
    called_at timestamp with time zone NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: tool_calls_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.tool_calls_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: tool_calls_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--



--
-- Name: users; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.users (
    id text NOT NULL,
    display_name text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: webauthn_credentials; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.webauthn_credentials (
    id bytea NOT NULL,
    user_id text NOT NULL,
    public_key bytea NOT NULL,
    sign_count integer DEFAULT 0 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: conversation_rule_violation id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.conversation_rule_violation ALTER COLUMN id SET DEFAULT nextval('public.conversation_rule_violation_id_seq'::regclass);


--
-- Name: conversations id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.conversations ALTER COLUMN id SET DEFAULT nextval('public.conversations_id_seq'::regclass);


--
-- Name: frozen_policy id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.frozen_policy ALTER COLUMN id SET DEFAULT nextval('public.frozen_policy_id_seq'::regclass);


--
-- Name: message_rule_violation id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.message_rule_violation ALTER COLUMN id SET DEFAULT nextval('public.message_rule_violation_id_seq'::regclass);


--
-- Name: messages id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.messages ALTER COLUMN id SET DEFAULT nextval('public.messages_id_seq'::regclass);


--
-- Name: policies id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.policies ALTER COLUMN id SET DEFAULT nextval('public.policies_id_seq'::regclass);


--
-- Name: responses id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.responses ALTER COLUMN id SET DEFAULT nextval('public.responses_id_seq'::regclass);


--
-- Name: tool_calls id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tool_calls ALTER COLUMN id SET DEFAULT nextval('public.tool_calls_id_seq'::regclass);


--
-- Name: conversation_rule_violation conversation_rule_violation_frozen_policy_id_rule_index_con_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.conversation_rule_violation
    ADD CONSTRAINT conversation_rule_violation_frozen_policy_id_rule_index_con_key UNIQUE (frozen_policy_id, rule_index, conversation_id);


--
-- Name: conversation_rule_violation conversation_rule_violation_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.conversation_rule_violation
    ADD CONSTRAINT conversation_rule_violation_pkey PRIMARY KEY (id);


--
-- Name: conversations conversations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.conversations
    ADD CONSTRAINT conversations_pkey PRIMARY KEY (id);


--
-- Name: copilot_runtime_tokens copilot_runtime_tokens_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.copilot_runtime_tokens
    ADD CONSTRAINT copilot_runtime_tokens_pkey PRIMARY KEY (id);


--
-- Name: frozen_policy frozen_policy_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.frozen_policy
    ADD CONSTRAINT frozen_policy_pkey PRIMARY KEY (id);


--
-- Name: frozen_policy frozen_policy_sha256_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.frozen_policy
    ADD CONSTRAINT frozen_policy_sha256_key UNIQUE (sha256);


--
-- Name: message_rule_violation message_rule_violation_frozen_policy_id_rule_index_message__key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.message_rule_violation
    ADD CONSTRAINT message_rule_violation_frozen_policy_id_rule_index_message__key UNIQUE (frozen_policy_id, rule_index, message_sha256);


--
-- Name: message_rule_violation message_rule_violation_frozen_policy_id_rule_index_message_id_k; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.message_rule_violation
    ADD CONSTRAINT message_rule_violation_frozen_policy_id_rule_index_message_id_k UNIQUE (frozen_policy_id, rule_index, message_id);


--
-- Name: message_rule_violation message_rule_violation_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.message_rule_violation
    ADD CONSTRAINT message_rule_violation_pkey PRIMARY KEY (id);


--
-- Name: messages messages_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.messages
    ADD CONSTRAINT messages_pkey PRIMARY KEY (sha256);


--
-- Name: policies policies_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.policies
    ADD CONSTRAINT policies_pkey PRIMARY KEY (id);


--
-- Name: responses responses_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.responses
    ADD CONSTRAINT responses_pkey PRIMARY KEY (id);


--
-- Name: schema_migrations schema_migrations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.schema_migrations
    ADD CONSTRAINT schema_migrations_pkey PRIMARY KEY (version);


--
-- Name: tool_calls tool_calls_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tool_calls
    ADD CONSTRAINT tool_calls_pkey PRIMARY KEY (id);


--
-- Name: users users_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (id);


--
-- Name: webauthn_credentials webauthn_credentials_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.webauthn_credentials
    ADD CONSTRAINT webauthn_credentials_pkey PRIMARY KEY (id);


--
-- Name: idx_conversations_app; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_conversations_app ON public.conversations USING btree (app);


--
-- Name: idx_conversations_latest_message_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_conversations_latest_message_id ON public.conversations USING btree (latest_message_id);


--
-- Name: idx_message_rule_violation_message_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_message_rule_violation_message_id ON public.message_rule_violation USING btree (message_id);


--
-- Name: idx_messages_id_unique; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_messages_id_unique ON public.messages USING btree (id);


--
-- Name: idx_messages_parent_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_messages_parent_id ON public.messages USING btree (parent_id);


--
-- Name: idx_messages_sha256; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_messages_sha256 ON public.messages USING btree (sha256);


--
-- Name: idx_responses_app_sent_t; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_responses_app_sent_t ON public.responses USING btree (app, sent_at);


--
-- Name: idx_tool_calls_app_name_called_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_tool_calls_app_name_called_at ON public.tool_calls USING btree (app, name, called_at);


--
-- Name: idx_webauthn_credentials_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_webauthn_credentials_user_id ON public.webauthn_credentials USING btree (user_id);


--
-- Name: conversation_rule_violation conversation_rule_violation_conversation_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.conversation_rule_violation
    ADD CONSTRAINT conversation_rule_violation_conversation_id_fkey FOREIGN KEY (conversation_id) REFERENCES public.conversations(id);


--
-- Name: conversation_rule_violation conversation_rule_violation_frozen_policy_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.conversation_rule_violation
    ADD CONSTRAINT conversation_rule_violation_frozen_policy_id_fkey FOREIGN KEY (frozen_policy_id) REFERENCES public.frozen_policy(id);


--
-- Name: conversations fk_conversations_latest_message_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.conversations
    ADD CONSTRAINT fk_conversations_latest_message_id FOREIGN KEY (latest_message_id) REFERENCES public.messages(id);


--
-- Name: message_rule_violation fk_message_rule_violation_message_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.message_rule_violation
    ADD CONSTRAINT fk_message_rule_violation_message_id FOREIGN KEY (message_id) REFERENCES public.messages(id);


--
-- Name: messages fk_messages_parent_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.messages
    ADD CONSTRAINT fk_messages_parent_id FOREIGN KEY (parent_id) REFERENCES public.messages(id);


--
-- Name: message_rule_violation message_rule_violation_frozen_policy_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.message_rule_violation
    ADD CONSTRAINT message_rule_violation_frozen_policy_id_fkey FOREIGN KEY (frozen_policy_id) REFERENCES public.frozen_policy(id);


--
-- Name: webauthn_credentials webauthn_credentials_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.webauthn_credentials
    ADD CONSTRAINT webauthn_credentials_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- PostgreSQL database dump complete
--



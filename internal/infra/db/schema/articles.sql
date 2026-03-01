CREATE TABLE public.articles (
	id serial4 NOT NULL,
	title varchar(200) NOT NULL,
	"content" text NOT NULL,
	category varchar(100) NULL,
	created_date timestamp DEFAULT CURRENT_TIMESTAMP NOT NULL,
	updated_date timestamp DEFAULT CURRENT_TIMESTAMP NOT NULL,
	status varchar(100) DEFAULT 'Draft'::character varying NOT NULL,
	CONSTRAINT articles_pkey PRIMARY KEY (id),
	CONSTRAINT articles_status_check CHECK (((status)::text = ANY ((ARRAY['Publish'::character varying, 'Draft'::character varying, 'Thrash'::character varying])::text[])))
);

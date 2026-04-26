-- Seed data paraJob Vacancy API
-- Execute após as migrações

-- Inserir vagas de exemplo
INSERT INTO vacancies (id, title, description, company, location, salary, job_type, work_model, requirements, benefits, status, created_at, updated_at)
VALUES
    ('11111111-1111-1111-1111-111111111111', 'Desenvolvedor Go Senior', 'Estamos procurando um desenvolvedor Go senior para nossa equipe de backend. O candidato ideal terá experiência com microsserviços, APIs RESTful e bancos de dados PostgreSQL.',
     'TechCorp', 'São Paulo, SP', 15000.00, 'CLT', 'Hybrid', 'Go, PostgreSQL, Docker, Kubernetes, APIs REST', 'Vale refeição, Plano de saúde, Gympass, Home office', 'open', NOW(), NOW()),

    ('22222222-2222-2222-2222-222222222222', 'Desenvolvedor Frontend React', 'Vaga para desenvolvedor frontend com experiência em React e TypeScript.',
     'StartupX', 'Remoto', 12000.00, 'CLT', 'Remote', 'React, TypeScript, Next.js, Styled Components, Git', 'VR, Plano de saúde, Licença maternidade estendida', 'open', NOW(), NOW()),

    ('33333333-3333-3333-3333-333333333333', 'Analista de Dados', 'Analista de dados para extrair insights de nossos dados de usuários.',
     'DataInsights', 'Rio de Janeiro, RJ', 10000.00, 'PJ', 'On-site', 'SQL, Python, Tableau, Excel avançado, PowerBI', 'Vale alimentação, Transporte', 'open', NOW(), NOW());

-- Inserir pessoas de exemplo
INSERT INTO people (id, first_name, last_name, email, phone, cpf, city, state, country, status, created_at, updated_at)
VALUES
    ('aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', 'João', ' Silva', 'joao.silva@email.com', '(11) 99999-8888', '12345678901', 'São Paulo', 'SP', 'Brasil', 'active', NOW(), NOW()),

    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbb', 'Maria', 'Santos', 'maria.santos@email.com', '(21) 98888-7777', '98765432109', 'Rio de Janeiro', 'RJ', 'Brasil', 'active', NOW(), NOW()),

    ('cccccccc-cccc-cccc-cccc-cccccccc', 'Pedro', 'Oliveira', 'pedro.oliveira@email.com', '(31) 97777-6666', '45678912300', 'Belo Horizonte', 'MG', 'Brasil', 'active', NOW(), NOW());

-- Inserir habilidades
INSERT INTO skills (id, name, category, created_at)
VALUES
    ('dddddddd-dddd-dddd-dddd-dddddddd', 'Go', 'technical', NOW()),
    ('eeeeeeee-eeee-eeee-eeee-eeeeeeee', 'PostgreSQL', 'technical', NOW()),
    ('ffffffff-ffff-ffff-ffff-ffffffff', 'Docker', 'technical', NOW()),
    ('11111111-1111-1111-1111-111111112', 'React', 'technical', NOW()),
    ('11111111-1111-1111-1111-111111113', 'Python', 'technical', NOW());

-- Relacionar habilidades com pessoas
INSERT INTO person_skills (id, person_id, skill_id, level, created_at)
VALUES
    ('22222222-2222-2222-2222-222222221', 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', 'dddddddd-dddd-dddd-dddd-dddddddd', 'expert', NOW()),
    ('22222222-2222-2222-2222-222222222', 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', 'eeeeeeee-eeee-eeee-eeee-eeeeeeee', 'advanced', NOW()),
    ('22222222-2222-2222-2222-222222223', 'bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbb', '11111111-1111-1111-1111-111111112', 'advanced', NOW()),
    ('22222222-2222-2222-2222-222222224', 'cccccccc-cccc-cccc-cccc-cccccccc', '11111111-1111-1111-1111-111111113', 'intermediate', NOW());

-- Inserir experiências profissionais
INSERT INTO experiences (id, person_id, title, company, location, start_date, end_date, is_current, description, created_at, updated_at)
VALUES
    ('33333333-3333-3333-3333-333333331', 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', 'Desenvolvedor Backend', 'Empresa Tech', 'São Paulo, SP', '2020-01-15', NULL, true, 'Desenvolvimento de APIs e microsserviços em Go', NOW(), NOW()),

    ('33333333-3333-3333-3333-333333332', 'bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbb', 'Desenvolvedor Frontend', 'Startup Inovadora', 'Remoto', '2021-06-01', '2023-12-31', false, 'Desenvolvimento de aplicações React', NOW(), NOW());

-- Inserir образования
INSERT INTO educations (id, person_id, institution, degree, field, start_date, end_date, is_current, description, created_at, updated_at)
VALUES
    ('44444444-4444-4444-4444-444444441', 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', 'USP', 'Bacharelado', 'Ciência da Computação', '2015-02-01', '2019-12-15', false, 'Formação em ciência da computação', NOW(), NOW()),

    ('44444444-4444-4444-4444-444444442', 'bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbb', 'PUC-Rio', 'Bacharelado', 'Sistemas de Informação', '2016-03-01', '2020-12-20', false, 'Formação em sistemas de informação', NOW(), NOW());
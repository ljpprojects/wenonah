-- Wenonah is meant for only one party to be able to create/modify repos, so we
-- don't bother with a user system, instead we use the keys to identify people
-- or systems with access
create table repositories(
    id bigint unsigned primary key,
    name varchar(24) not null unique,
    creator_key_fingerprint varbinary(32) not null,
    objects_are_sha1 tinyint not null -- 1 is true
);

create table signatures(
    id varbinary(28) primary key, -- SHA224 hash of formatted signature
    name varchar(64) not null,
    email varchar(96) not null,
    time datetime not null
);

create table blobs(
    repo bigint unsigned not null references repositories(id) on delete cascade,
    id varbinary(32) not null,
    primary key (repo, id),

    content blob not null
);

create table trees(
    repo bigint unsigned not null references repositories(id) on delete cascade,
    id varbinary(32) not null,
    primary key (repo, id)
);

create table tree_entries(
    repo bigint unsigned not null references repositories(id) on delete cascade,
    tree varbinary(32) not null,
    object varbinary(32) not null,
    mode int not null,
    name varchar(128),

    foreign key (repo, tree) references trees(repo, id) on delete cascade
);

create table commits(
    repo bigint unsigned not null references repositories(id) on delete cascade,
    id varbinary(32) not null, -- Should be 20 OR 32 bytes OTHERWISE, matching repos object format
    primary key (repo, id),

    tree varbinary(32) not null,
    author varbinary(28) not null references signatures(id) on delete restrict,
    committer varbinary(28) not null references signatures(id) on delete restrict,
    message text not null,
    gpgsig varbinary(512),

    foreign key (repo, tree) references trees(repo, id) on delete restrict
);

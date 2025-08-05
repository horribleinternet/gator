# Gator
_Pointless BS_

Gator is blog aggregator that allows you to print RSS feeds to your console for some damn reason,
and only requires installing Go and PostgreSQL because that's convenient.

## Installing Go
Go can be installed through webinstall at [Link](https://webinstall.dev/golang/) on a Unix-like system
as long as it is Linux, MacOS, or that stupid Ubuntu thing for Windows.

## Installing PostgreSQL
You have to install a whole database system just to look at RSS on the command line. If you are
that much of a masochist, you can install PostgreSQL on a Unix-like operating as long as it is
Linux, MacOS, or that stupid Ubuntu thing for Windows. Use `brew` on MacOS and `apt install`
on an actual Unix-like system, as long as it is, what, Debian distributions that have apt? I
forget.

## Running Postgres
You can start the server with `brew services start postgresql@15` on Mac, and
`sudo service postgresql start` on those system with apt. Again, this is all so you can look
at RSS feeds on the command line!

## Database tables
Yeah if you were really going to run this you'd have to use `goose` to set up the tables but
really who is going to do that.

## Installing gator (<- the name is lower case)
After pull down the project from github, you have to compile the damn thing. Do this by running
`go install` from the root of the project. Then you'll get some error that I've never seen and
when you post online trying to fix it everyone will ignore you or maybe tell you your stupid (yes
I know it should be you're but they won't).

## Oh yeah there's a config file
In the root of your home directory called ~ (tilde, or maybe eñe if you'd only seen it over a
n in Spanish class and called it that and got laughed at in elementary school), you need to place
a config file called _.gatorconfig.json_ which is looks like:
```
{
    "db_url":"postgres://postgres:postgres@localhost:5432/gator?sslmode=disable",
    "current_user_name":""
}
```
The db_url value should be the connect string to your PostgreSQL database and current_user_name
is blank.

## Usage
You can run it with `./gator agg' _interval_ to run it in the background in one terminal and pass
various command to it to add users and feeds and browse those feed from another terminal. This is
covered in the man page. What, you didn't get the man page? Well, certainly you can ask online
about it. As noted above, that always works.

import re

TODO_ID = r"S\d+-\d+"
STREAM_DIR = re.compile(r"stream-(\d+)-[a-z0-9][a-z0-9-]*")
TODO_NAME = re.compile(r"TODO-S(\d+)-\d+")

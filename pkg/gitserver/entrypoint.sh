#!/bin/bash

# Copyright 2026 Alexandre Mahdhaoui
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

ssh-keygen -A

if [ ! -d "/srv/git" ]; then
    mkdir -p /srv/git
fi

if [ -f /tmp/authorized_keys ]; then
    cp /tmp/authorized_keys /home/git/.ssh/
    chmod 600 /home/git/.ssh/authorized_keys
    chown git:git /home/git/.ssh/authorized_keys
    rm -f /tmp/authorized_keys
fi

exec /usr/sbin/sshd -D -e

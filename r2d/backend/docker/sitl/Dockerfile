FROM registry.ctflab.local/ctffinal122026/ubuntu:22.04 AS build
ARG ARDUPILOT_REF=Copter-4.5.7
ENV DEBIAN_FRONTEND=noninteractive PIP_NO_CACHE_DIR=1
RUN apt-get update && apt-get install -y --no-install-recommends build-essential ccache pkg-config git python3 python3-dev python3-pip libxml2-dev libxslt1-dev && rm -rf /var/lib/apt/lists/*
RUN pip3 install empy==3.3.4 pymavlink==2.4.41 future==0.18.3 lxml==4.9.4 pexpect==4.9.0 pyserial==3.5 MAVProxy==1.8.69
RUN git clone --depth 1 --branch ${ARDUPILOT_REF} --recurse-submodules --shallow-submodules https://github.com/ArduPilot/ardupilot.git /ardupilot
WORKDIR /ardupilot
RUN ./waf configure --board sitl && ./waf copter -j2

FROM registry.ctflab.local/ctffinal122026/ubuntu:22.04
ENV DEBIAN_FRONTEND=noninteractive PYTHONUNBUFFERED=1 MAV_OUT=agent-1
RUN apt-get update && apt-get install -y --no-install-recommends python3 libxml2 libxslt1.1 && rm -rf /var/lib/apt/lists/*
COPY --from=build /usr/local/lib/python3.10/dist-packages /usr/local/lib/python3.10/dist-packages
COPY --from=build /usr/local/bin/mavproxy.py /usr/local/bin/mavproxy.py
COPY --from=build /ardupilot/build/sitl/bin/arducopter /ardupilot/arducopter
COPY --from=build /ardupilot/Tools/autotest/default_params/copter.parm /ardupilot/copter.parm
COPY start-sitl.sh /usr/local/bin/start-sitl
RUN chmod 755 /usr/local/bin/start-sitl /usr/local/bin/mavproxy.py
WORKDIR /ardupilot
CMD ["start-sitl"]

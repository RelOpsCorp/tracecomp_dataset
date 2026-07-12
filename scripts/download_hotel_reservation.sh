#!/bin/bash

CONFIG=$1

OPS=("FrontEndServiceServer_SearchHandler" "FrontEndServiceServer_UserHandler" "FrontEndServiceServer_RecommendHandler" "FrontEndServiceServer_ReservationHandler")
#OPS=("FrontEndServiceServer_SearchHandler" )

for op in ${OPS[*]}
do
    ./scripts/download_traces.sh unknown_service%3Afrontend_service_process $op ./applications/hotel_reservation/traces/ $CONFIG
done
